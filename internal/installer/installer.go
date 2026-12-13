// Package installer applies install plans to a project's .agents directory.
// Every managed file is hash-tracked; modified or unmanaged files are never
// silently overwritten.
package installer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/automation"
	"github.com/Hassan-ach/bagent/internal/catalog/bulk"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/Hassan-ach/bagent/internal/hash"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
)

const agentsDir = ".agents"

// Installer applies plans relative to one project root.
type Installer struct {
	catalog      domain.Catalog
	root         string
	registry     *adapters.Registry
	harnesses    []string
	harnessesSet bool
	agentsOnly   bool
	log          logging.Logger
}

var _ domain.Installer = (*Installer)(nil)

// New creates an installer for root using an adapter registry. The registry
// is shared with the composition root instead of being rebuilt per installer.
func New(c domain.Catalog, root string, reg *adapters.Registry) *Installer {
	return &Installer{catalog: c, root: root, registry: reg}
}

// Preview renders a plan as human-readable text without writing anything.
func (i *Installer) Preview(_ context.Context, plan domain.InstallPlan) (string, error) {
	var b strings.Builder
	b.WriteString("Installation plan:\n")
	if len(plan.Actions) == 0 {
		b.WriteString("  (no changes)\n")
	}
	for _, a := range plan.Actions {
		fmt.Fprintf(&b, "  %-9s %s", a.Kind, a.ID)
		if a.From != "" {
			fmt.Fprintf(&b, " (%s -> %s)", a.From, a.To)
		} else if a.To != "" {
			fmt.Fprintf(&b, " (%s)", a.To)
		}
		if a.Because != "" {
			fmt.Fprintf(&b, " — %s", a.Because)
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

// Apply writes the plan, records hashes, renders adapters and persists state.
func (i *Installer) Apply(ctx context.Context, plan domain.InstallPlan, cfg domain.ProjectConfig) (domain.ApplyResult, error) {
	result := domain.ApplyResult{Installed: []domain.InstalledEntry{}}
	policy := cfg.Conflict
	if policy == "" {
		policy = domain.ConflictFail
	}
	if !policy.Valid() {
		return result, domain.NewInvalidManifest(fmt.Sprintf("invalid conflict policy %q: use fail, skip, backup or force", policy)).
			WithContext("policy", string(policy))
	}
	agentsRoot := filepath.Join(i.root, agentsDir)
	entries, err := manifest.LoadInstalled(filepath.Join(agentsRoot, manifest.InstalledFile))
	if err != nil {
		return result, err
	}
	lockPath := filepath.Join(agentsRoot, manifest.LockFile)
	lockAbsent := !fsx.Exists(lockPath)
	lockMissing := lockAbsent
	lock, err := manifest.LoadLockfile(lockPath)
	if err != nil {
		return result, err
	}
	// An empty lockfile (truncated, hand-edited, botched merge) proves as
	// little as a deleted one when manifest.json still records installs.
	if len(lock.Resources) == 0 && len(entries) > 0 {
		lockMissing = true
	}
	locked := lockedFiles(lock)
	// With the whole lockfile gone, manifest.json is the only ownership
	// record left. A partial lockfile stays conservative: an untracked path
	// is still treated as unmanaged.
	adopted := map[string]bool{}
	if lockMissing {
		adopted = adoptedFiles(entries)
	}
	// Removal is destructive, so it only trusts manifest.json when the
	// lockfile is truly gone, not merely empty.
	removeAdopted := adopted
	if !lockAbsent {
		removeAdopted = map[string]bool{}
	}
	byID := make(map[string]domain.InstalledEntry, len(entries))
	for _, e := range entries {
		byID[e.ID] = e
	}
	ignored := map[string]bool{}
	// The local marker is derived state: reconcile it from the project-local
	// catalog on every apply so repairs and keeps cannot clear or miss it.
	for id, e := range byID {
		local, err := isProjectLocal(i.root, id)
		if err != nil {
			return result, err
		}
		e.Local = local
		byID[id] = e
	}

	for _, action := range plan.Actions {
		switch action.Kind {
		case domain.ActionRemove:
			if err := i.remove(ctx, action.ID, byID, locked, removeAdopted, policy, &result); err != nil {
				return result, err
			}
		case domain.ActionAdd, domain.ActionUpgrade, domain.ActionDowngrade:
			if err := i.install(ctx, action, byID, locked, adopted, policy, ignored, &result); err != nil {
				return result, err
			}
		case domain.ActionKeep:
			if err := i.verifyKeep(ctx, action, byID, locked, adopted, policy, ignored, &result); err != nil {
				return result, err
			}
		}
	}

	if err := i.renderAdapters(ctx, byID, locked, adopted, policy, ignored, &result); err != nil {
		return result, err
	}

	installed := make([]domain.InstalledEntry, 0, len(byID))
	for _, e := range byID {
		installed = append(installed, e)
	}
	sort.Slice(installed, func(a, b int) bool { return installed[a].ID < installed[b].ID })

	cfg = syncConfig(cfg, byID, i.catalog)
	if err := manifest.SaveProject(filepath.Join(agentsRoot, manifest.ConfigFile), cfg); err != nil {
		return result, err
	}
	if err := manifest.SaveInstalled(filepath.Join(agentsRoot, manifest.InstalledFile), installed); err != nil {
		return result, err
	}

	lock.Version = 1
	lock.GeneratedAt = time.Now().UTC()
	lock.Resources = make(map[string]domain.LockedResource, len(byID))
	skipped := skippedPaths(result.Conflicts)
	for _, e := range installed {
		r, err := i.catalog.Get(ctx, e.ID)
		if err != nil {
			return result, err
		}
		deps := make([]string, 0, len(r.Manifest.Dependencies))
		for _, d := range r.Manifest.Dependencies {
			deps = append(deps, d.ID)
		}
		files := make([]domain.LockedFile, 0, len(e.Files))
		for _, rel := range e.Files {
			path, err := fsx.SafePath(i.root, rel)
			if err != nil {
				return result, err
			}
			if err := writeLockedFile(&files, path, rel, locked, skipped); err != nil {
				return result, err
			}
		}
		lock.Resources[e.ID] = domain.LockedResource{
			ID: e.ID, Version: e.Version, Checksum: e.Checksum,
			Source:  domain.SourceRef{Catalog: e.Catalog, Path: r.Origin.Path},
			Depends: deps, Files: files,
		}
	}
	if err := manifest.SaveLockfile(filepath.Join(agentsRoot, manifest.LockFile), lock); err != nil {
		return result, err
	}
	result.Installed = installed
	return result, nil
}

func (i *Installer) install(ctx context.Context, action domain.PlanAction, byID map[string]domain.InstalledEntry, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy, ignored map[string]bool, result *domain.ApplyResult) error {
	r, err := i.catalog.Get(ctx, action.ID)
	if err != nil {
		return err
	}
	if existing, ok := byID[r.Manifest.ID]; ok && existing.Checksum == r.Origin.Checksum && action.Kind == domain.ActionAdd {
		allTracked := true
		for _, rel := range existing.Files {
			expected, tracked := locked[rel]
			if !tracked {
				// Let the normal install loop decide: with a wholly missing
				// lockfile it checks content before adopting, otherwise the
				// path stays unmanaged.
				allTracked = false
				break
			}
			actual, err := hash.File(filepath.Join(i.root, filepath.FromSlash(rel)))
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					return domain.NewManagedFileModified(rel)
				}
				return domain.ErrReadFailed(rel, err)
			}
			if actual != expected {
				return domain.NewManagedFileModified(rel)
			}
		}
		if allTracked {
			return nil
		}
	}
	files := append([]string(nil), r.Manifest.Files...)
	sort.Strings(files)
	var existingFiles []string
	if existing, ok := byID[r.Manifest.ID]; ok {
		existingFiles = existing.Files
	}
	written := make([]string, 0, len(files))
	wrote := false
	for _, name := range files {
		data, ok := r.Content.Files[name]
		if !ok {
			return domain.NewInvalidManifest(fmt.Sprintf("resource %q is missing file %s", r.Manifest.ID, name))
		}
		rel := filepath.ToSlash(filepath.Join(agentsDir, r.Manifest.Type.Plural(), r.Manifest.ID, filepath.FromSlash(name)))
		if ignored[rel] {
			continue
		}
		path, err := fsx.SafePath(i.root, rel)
		if err != nil {
			return err
		}
		// Byte-identical content is never a conflict: there is nothing to
		// overwrite. This also adopts files staged in place by fetch, which
		// writes a resource's manifest and payload into .agents before the
		// install plan runs.
		if current, readErr := os.ReadFile(path); readErr == nil {
			if string(current) == string(data) {
				written = append(written, rel)
				continue
			}
		} else if !errors.Is(readErr, fs.ErrNotExist) {
			return readErr
		}
		conflict, err := checkWrite(i.root, rel, data, locked, adopted, policy)
		if err != nil {
			return err
		}
		if conflict != nil {
			addConflict(result, *conflict)
			if conflict.Resolution == "skip" {
				// Keep the file tracked only if it already was; an unmanaged
				// file stays unmanaged and is never adopted.
				if contains(existingFiles, rel) {
					written = append(written, rel)
				}
				continue
			}
		}
		if err := fsx.WriteFile(i.root, rel, data, 0o644); err != nil {
			return err
		}
		wrote = true
		// Register the file as managed for this apply so adapter rendering in
		// the same run can write to the same path without being mistaken for
		// an unmanaged collision.
		locked[rel] = hash.Bytes(data)
		written = append(written, rel)
	}
	direct := true
	versionChanged := false
	if existing, ok := byID[r.Manifest.ID]; ok {
		direct = existing.Direct
		versionChanged = existing.Version != r.Manifest.Version
	}
	// A pinned version change is a change to the project even when the
	// payload bytes are identical.
	if wrote || versionChanged {
		result.Changed++
	}
	local, err := isProjectLocal(i.root, r.Manifest.ID)
	if err != nil {
		return err
	}
	for _, h := range unique(i.harnessNames()) {
		for _, cap := range r.Manifest.Compatibility.Harnesses {
			if cap.Name == h && cap.Strategy == domain.StrategyUnsupported {
				result.Unmanaged = append(result.Unmanaged, fmt.Sprintf("resource %s declares harness %s as unsupported", r.Manifest.ID, h))
			}
		}
	}
	byID[r.Manifest.ID] = domain.InstalledEntry{
		ID: r.Manifest.ID, Version: r.Manifest.Version, Checksum: r.Origin.Checksum,
		Catalog: r.Origin.Catalog, Files: written, Direct: direct, Local: local,
	}
	return nil
}

// verifyKeep checks the managed files of a resource that is not being
// reinstalled. Missing files trigger a repair install; modified files follow
// the project conflict policy so a sync or update never silently adopts user
// edits into the lockfile.
func (i *Installer) verifyKeep(ctx context.Context, action domain.PlanAction, byID map[string]domain.InstalledEntry, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy, ignored map[string]bool, result *domain.ApplyResult) error {
	entry, ok := byID[action.ID]
	if !ok {
		return nil
	}
	repair := false
	var untracked []string
	for _, rel := range entry.Files {
		path, err := fsx.SafePath(i.root, rel)
		if err != nil {
			return domain.NewPathTraversal(rel, err)
		}
		actual, err := hash.File(path)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				return domain.ErrReadFailed(rel, err)
			}
			repair = true
			continue
		}
		expected, tracked := locked[rel]
		if !tracked {
			if adopted[rel] {
				// The whole lockfile is gone but manifest.json says this
				// path is ours. Reinstall through checkWrite, which adopts
				// identical content and applies the conflict policy to
				// anything that may hold user edits.
				repair = true
				continue
			}
			// A managed path with no lockfile entry is an unmanaged file as
			// far as the installer can prove: never adopt its content.
			switch policy {
			case domain.ConflictForce:
				repair = true
			case domain.ConflictSkip:
				addConflict(result, domain.Conflict{Path: rel, Kind: domain.ConflictUnmanaged, Resolution: string(policy)})
				ignored[rel] = true
				untracked = append(untracked, rel)
			default:
				return domain.NewUnmanagedCollision(rel)
			}
			continue
		}
		if actual == expected {
			continue
		}
		// A file that already matches what the catalog holds is not a user
		// edit: fetch stages new content in place before the plan runs, so
		// repair it instead of reporting a conflict.
		if i.matchesCatalog(ctx, action.ID, rel, actual) {
			repair = true
			continue
		}
		switch policy {
		case domain.ConflictFail:
			return domain.NewManagedFileModified(rel)
		case domain.ConflictSkip:
			// Record the conflict so the lockfile refresh preserves the old
			// hash instead of re-baselining the user's edit.
			addConflict(result, domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)})
		default: // backup, force
			repair = true
		}
	}
	if repair {
		if err := i.install(ctx, domain.PlanAction{Kind: domain.ActionUpgrade, ID: action.ID}, byID, locked, adopted, policy, ignored, result); err != nil {
			return fmt.Errorf("repair %s: %w", action.ID, err)
		}
	}
	if len(untracked) > 0 {
		e := byID[action.ID]
		kept := e.Files[:0]
		for _, rel := range e.Files {
			if !contains(untracked, rel) {
				kept = append(kept, rel)
			}
		}
		e.Files = kept
		byID[action.ID] = e
	}
	return nil
}

// matchesCatalog reports whether rel on disk still matches the catalog payload
// for id. It distinguishes in-place updates from user edits.
func (i *Installer) matchesCatalog(ctx context.Context, id, rel, actual string) bool {
	r, err := i.catalog.Get(ctx, id)
	if err != nil {
		return false
	}
	for name, data := range r.Content.Files {
		want := filepath.ToSlash(filepath.Join(agentsDir, r.Manifest.Type.Plural(), r.Manifest.ID, filepath.FromSlash(name)))
		if want == rel {
			return hash.Bytes(data) == actual
		}
	}
	return false
}

// A skipped file keeps its previous hash so the lockfile never silently
// adopts user edits; a vanished file keeps its old hash instead of aborting
// the apply.
func writeLockedFile(files *[]domain.LockedFile, path, rel string, locked map[string]string, skipped map[string]bool) error {
	sum, err := hash.File(path)
	if err != nil {
		if old, ok := locked[rel]; ok && errors.Is(err, fs.ErrNotExist) {
			*files = append(*files, domain.LockedFile{Path: rel, SHA256: old})
			return nil
		}
		return domain.ErrReadFailed(rel, err)
	}
	if old, ok := locked[rel]; ok && skipped[rel] {
		sum = old
	}
	*files = append(*files, domain.LockedFile{Path: rel, SHA256: sum})
	return nil
}

func addConflict(result *domain.ApplyResult, c domain.Conflict) {
	for _, existing := range result.Conflicts {
		if existing.Path == c.Path && existing.Kind == c.Kind {
			return
		}
	}
	result.Conflicts = append(result.Conflicts, c)
}

func skippedPaths(conflicts []domain.Conflict) map[string]bool {
	out := map[string]bool{}
	for _, c := range conflicts {
		if c.Resolution == string(domain.ConflictSkip) {
			out[c.Path] = true
		}
	}
	return out
}

func (i *Installer) remove(_ context.Context, id string, byID map[string]domain.InstalledEntry, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy, result *domain.ApplyResult) error {
	entry, ok := byID[id]
	if !ok {
		return nil
	}
	removed := false
	skipped := false
	for _, rel := range entry.Files {
		conflict, err := checkRemove(i.root, rel, locked, adopted, policy)
		if err != nil {
			return err
		}
		if conflict != nil {
			addConflict(result, *conflict)
			if conflict.Resolution == "skip" {
				skipped = true
				continue
			}
		}
		if err := fsx.Remove(i.root, rel); err != nil {
			return err
		}
		removed = true
	}
	if entry.Local && skipped {
		// Keep the entry so a later removal can finish; the files and the
		// local manifests are still there.
		byID[id] = entry
	} else {
		delete(byID, id)
	}
	if removed {
		result.Changed++
	}
	if entry.Local && !skipped {
		if err := removeLocalCatalogEntry(i.root, id); err != nil {
			return err
		}
	}
	return nil
}

// Only the catalog layout <category>/<plural>/<id> counts, and the manifest
// must really carry that id: a fetched resource may bundle example resources
// with the same directory name.
func findLocalManifests(base, id string) ([]string, error) {
	if !fsx.Exists(base) {
		return nil, nil
	}
	var matches []string
	err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() || d.Name() != id {
			return nil
		}
		// A directory that merely shares the name may be a category
		// component; only the catalog layout counts, and only then prune.
		if m, err := manifest.LoadManifest(path); err == nil && m.ID == id && filepath.Base(filepath.Dir(path)) == m.Type.Plural() {
			matches = append(matches, path)
			return filepath.SkipDir
		}
		return nil
	})
	return matches, err
}

// isProjectLocal reports whether id has a project-owned catalog entry: a
// manifest.yaml beside the installed copy under .agents/<plural>/<id>, or in
// the legacy .agents/fetched tree.
func isProjectLocal(root, id string) (bool, error) {
	matches, err := findLocalManifests(filepath.Join(root, agentsDir), id)
	return len(matches) > 0, err
}

// removeLocalCatalogEntry drops the source metadata of a removed local
// resource. Installed payload files were already handled by remove, so only
// manifest.yaml/source.yaml (and the bulk ownership record) are deleted; a
// directory holding user-modified leftovers is never removed recursively.
func removeLocalCatalogEntry(root, id string) error {
	agentsRoot := filepath.Join(root, agentsDir)
	legacy := filepath.Join(agentsRoot, "fetched")
	matches, err := findLocalManifests(agentsRoot, id)
	if err != nil {
		return err
	}
	for _, path := range matches {
		if strings.HasPrefix(path, legacy+string(filepath.Separator)) {
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			continue
		}
		for _, name := range []string{manifest.ManifestFile, manifest.SourceFile} {
			if err := os.Remove(filepath.Join(path, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		if rel, err := filepath.Rel(agentsRoot, path); err == nil {
			if err := bulk.Forget(agentsRoot, filepath.ToSlash(rel)); err != nil {
				return err
			}
		}
		_ = os.Remove(path)
	}
	return nil
}

func (i *Installer) renderAdapters(ctx context.Context, byID map[string]domain.InstalledEntry, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy, ignored map[string]bool, result *domain.ApplyResult) error {
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	resources := make([]domain.Resource, 0, len(ids))
	for _, id := range ids {
		r, err := i.catalog.Get(ctx, byID[id].ID)
		if err != nil {
			return err
		}
		resources = append(resources, r)
	}
	desired := map[string][]byte{}
	producers := map[string]map[string]bool{}
	add := func(id, path string, data []byte) {
		desired[path] = mergeContent(desired[path], data)
		if producers[path] == nil {
			producers[path] = map[string]bool{}
		}
		producers[path][id] = true
	}
	for _, name := range unique(i.harnessNames()) {
		adapter, err := i.registry.Get(name)
		if err != nil {
			result.Unmanaged = append(result.Unmanaged, "adapter "+name+" is not registered")
			continue
		}
		// The adapter's layout, not its name, decides what it handles and
		// where. Automation is routed to the adapter's own renderer when it
		// implements one, otherwise to the shared renderer keyed by layout.
		layout := adapters.LayoutOf(adapter)
		var supported, automations []domain.Resource
		for _, r := range resources {
			if !layout.Supports(r.Manifest.Type) {
				continue
			}
			if r.Manifest.Type == domain.TypeAutomation {
				automations = append(automations, r)
				continue
			}
			supported = append(supported, r)
		}
		if batch, ok := adapter.(domain.BatchAdapter); ok {
			if len(supported) > 0 {
				outputs, err := batch.RenderAll(ctx, supported, domain.RenderConfig{ProjectRoot: i.root})
				if err != nil {
					return domain.NewAdapterRenderFailed(name, err)
				}
				owners := make([]string, 0, len(supported))
				for _, r := range supported {
					owners = append(owners, r.Manifest.ID)
				}
				for _, file := range outputs {
					if !file.Managed {
						continue
					}
					desired[file.Path] = mergeContent(desired[file.Path], file.Data)
					if producers[file.Path] == nil {
						producers[file.Path] = map[string]bool{}
					}
					for _, owner := range owners {
						producers[file.Path][owner] = true
					}
				}
			}
		} else {
			for _, r := range supported {
				outputs, err := adapter.Render(ctx, r, domain.RenderConfig{ProjectRoot: i.root})
				if err != nil {
					return domain.NewAdapterRenderFailed(name, err)
				}
				for _, file := range outputs {
					if file.Managed {
						add(r.Manifest.ID, file.Path, file.Data)
					}
				}
			}
		}
		for _, r := range automations {
			var outputs []domain.OutputFile
			if owner, ok := adapter.(domain.AutomationAdapter); ok {
				outputs, err = owner.RenderAutomation(ctx, r, domain.RenderConfig{ProjectRoot: i.root})
			} else {
				outputs, err = automation.Render(r, layout.Harness)
			}
			if err != nil {
				return domain.NewAdapterRenderFailed(name, err)
			}
			for _, file := range outputs {
				if file.Managed {
					add(r.Manifest.ID, file.Path, file.Data)
				}
			}
		}
	}
	paths := make([]string, 0, len(desired))
	for path := range desired {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, rel := range paths {
		if ignored[rel] {
			continue
		}
		data := desired[rel]
		conflict, err := checkWrite(i.root, rel, data, locked, adopted, policy)
		if err != nil {
			return err
		}
		if conflict != nil {
			addConflict(result, *conflict)
			if conflict.Resolution == "skip" {
				continue
			}
		}
		path, err := fsx.SafePath(i.root, rel)
		if err != nil {
			return err
		}
		current, readErr := os.ReadFile(path)
		if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
			return readErr
		}
		if readErr != nil || string(current) != string(data) {
			if err := fsx.WriteFile(i.root, rel, data, 0o644); err != nil {
				return err
			}
			result.Rendered++
		}
		for id := range producers[rel] {
			e := byID[id]
			if !contains(e.Files, rel) {
				e.Files = append(e.Files, rel)
				byID[id] = e
			}
		}
	}
	return nil
}

// JSON objects are deep-merged so settings.json can hold both mcpServers
// and hooks; everything else is appended in order.
func mergeContent(existing, incoming []byte) []byte {
	if len(existing) == 0 {
		return append([]byte(nil), incoming...)
	}
	var a, b map[string]interface{}
	if json.Unmarshal(existing, &a) == nil && json.Unmarshal(incoming, &b) == nil {
		merged := deepMerge(a, b)
		if data, err := json.MarshalIndent(merged, "", "  "); err == nil {
			return append(data, '\n')
		}
	}
	out := append([]byte(nil), existing...)
	return append(out, incoming...)
}

func deepMerge(a, b map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		existing, ok := out[k]
		if !ok {
			out[k] = v
			continue
		}
		em, eok := existing.(map[string]interface{})
		vm, vok := v.(map[string]interface{})
		if eok && vok {
			out[k] = deepMerge(em, vm)
			continue
		}
		ea, eok := existing.([]interface{})
		va, vok := v.([]interface{})
		if eok && vok {
			out[k] = append(ea, va...)
			continue
		}
		out[k] = v
	}
	return out
}

// Defaults to all registered adapters when unset; an explicit empty list
// renders no adapters, and agents-only installs render just the AGENTS.md
// entrypoint.
func (i *Installer) harnessNames() []string {
	if i.agentsOnly {
		if name := i.registry.DefaultEntrypoint(); name != "" {
			return []string{name}
		}
		return i.registry.Names()
	}
	if !i.harnessesSet {
		return i.registry.Names()
	}
	return i.harnesses
}

// SetHarnesses configures which adapters render during Apply. An empty list is
// meaningful: it renders no harness projections at all.
func (i *Installer) SetHarnesses(names []string) {
	i.harnesses = append([]string(nil), names...)
	i.harnessesSet = true
}

// SetAgentsOnly limits rendering to .agents/ and AGENTS.md.
func (i *Installer) SetAgentsOnly(v bool) { i.agentsOnly = v }

// SetLogger sets the structured logger for the installer.
func (i *Installer) SetLogger(l logging.Logger) { i.log = l }

func checkWrite(root, rel string, data []byte, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy) (*domain.Conflict, error) {
	path, err := fsx.SafePath(root, rel)
	if err != nil {
		return nil, err
	}
	if !fsx.Exists(path) {
		return nil, nil
	}
	expected, tracked := locked[rel]
	if !tracked {
		if adopted[rel] {
			// The path is ours per manifest.json but its hash was lost (for
			// example the lockfile was deleted). Adopt it only when the file
			// is exactly what we are about to write; otherwise it may hold
			// user edits and follows the conflict policy.
			current, readErr := os.ReadFile(path)
			if readErr == nil && string(current) == string(data) {
				return nil, nil
			}
			if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
				return nil, readErr
			}
		} else {
			c := &domain.Conflict{Path: rel, Kind: domain.ConflictUnmanaged, Resolution: string(policy)}
			if policy == domain.ConflictForce {
				return c, nil
			}
			return c, domain.NewUnmanagedCollision(rel)
		}
		c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
		switch policy {
		case domain.ConflictFail:
			return c, domain.NewManagedFileModified(rel)
		case domain.ConflictSkip:
			// Record what we wanted to write, not the user's edit, so the
			// conflict resurfaces on the next run instead of being adopted.
			locked[rel] = hash.Bytes(data)
			return c, nil
		case domain.ConflictBackup:
			if err := os.Rename(path, path+".bak"); err != nil {
				return nil, err
			}
			return c, nil
		default:
			return c, nil
		}
	}
	actual, err := hash.File(path)
	if err != nil {
		return nil, err
	}
	if actual == expected {
		return nil, nil
	}
	c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
	switch policy {
	case domain.ConflictFail:
		return c, domain.NewManagedFileModified(rel)
	case domain.ConflictSkip:
		return c, nil
	case domain.ConflictBackup:
		if err := os.Rename(path, path+".bak"); err != nil {
			return nil, err
		}
		return c, nil
	default:
		return c, nil
	}
}

func checkRemove(root, rel string, locked map[string]string, adopted map[string]bool, policy domain.ConflictPolicy) (*domain.Conflict, error) {
	path, err := fsx.SafePath(root, rel)
	if err != nil {
		return nil, err
	}
	if !fsx.Exists(path) {
		return nil, nil
	}
	expected, tracked := locked[rel]
	if !tracked {
		if adopted[rel] {
			// Ours per manifest.json but without a hash: let the policy
			// decide instead of pretending it is somebody else's file.
			c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
			if policy == domain.ConflictFail {
				return c, domain.NewManagedFileModified(rel)
			}
			return c, nil
		}
		return &domain.Conflict{Path: rel, Kind: domain.ConflictUnmanaged, Resolution: string(policy)}, domain.NewUnmanagedCollision(rel)
	}
	actual, err := hash.File(path)
	if err != nil {
		return nil, err
	}
	if actual == expected {
		return nil, nil
	}
	c := &domain.Conflict{Path: rel, Kind: domain.ConflictModified, Resolution: string(policy)}
	if policy == domain.ConflictFail {
		return c, domain.NewManagedFileModified(rel)
	}
	return c, nil
}

// They stay ours even when the lockfile lost their hashes, so repairs do not
// mistake them for unmanaged files.
func adoptedFiles(entries []domain.InstalledEntry) map[string]bool {
	out := map[string]bool{}
	for _, e := range entries {
		for _, rel := range e.Files {
			out[rel] = true
		}
	}
	return out
}

func lockedFiles(l domain.Lockfile) map[string]string {
	out := map[string]string{}
	for _, r := range l.Resources {
		for _, f := range r.Files {
			out[f.Path] = f.SHA256
		}
	}
	return out
}

func syncConfig(cfg domain.ProjectConfig, byID map[string]domain.InstalledEntry, c domain.Catalog) domain.ProjectConfig {
	out := cfg.Clone()
	known := map[string]bool{}
	for i := range out.Resources {
		known[out.Resources[i].ID] = true
	}
	for id := range byID {
		if !known[id] {
			out.Resources = append(out.Resources, domain.SelectedResource{ID: id, Direct: false})
		}
	}
	for i := range out.Resources {
		sel := &out.Resources[i]
		if sel.Direct == false {
			if e, ok := byID[sel.ID]; ok {
				sel.Direct = e.Direct
			}
		}
		if r, err := c.Get(context.Background(), sel.ID); err == nil {
			sel.Dependencies = make([]string, 0, len(r.Manifest.Dependencies))
			for _, d := range r.Manifest.Dependencies {
				sel.Dependencies = append(sel.Dependencies, d.ID)
			}
		}
	}
	sort.Slice(out.Resources, func(a, b int) bool { return out.Resources[a].ID < out.Resources[b].ID })
	return out
}

func unique(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range values {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}
