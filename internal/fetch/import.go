package fetch

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/catalog/bulk"
	"github.com/Hassan-ach/bagent/internal/discovery"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/importer"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/meta"
	"github.com/Hassan-ach/bagent/internal/validation"
)

// Imported describes one resource written into the catalog.
type Imported struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Category string `json:"category"`
	Path     string `json:"path,omitempty"`
}

// ImportReport summarizes what an import did or would do.
type ImportReport struct {
	Written []Imported        `json:"written"`
	Skipped []string          `json:"skipped"`
	Renamed map[string]string `json:"renamed,omitempty"`
	ByType  map[string]int    `json:"by_type"`
}

// ImportOptions configures importing selected findings into a catalog.
type ImportOptions struct {
	Root       string
	Source     Source
	Revision   string
	Findings   []Finding
	CatalogDir string
	Category   string
	DryRun     bool
	// Flat writes resources as <plural>/<id> instead of
	// <category>/<plural>/<id>. The manifest keeps its category; only the
	// on-disk layout changes. Used when the destination is the project's
	// canonical .agents tree, which harnesses and sync both resolve directly.
	Flat bool
	// ReplaceSameOrigin updates a resource in place when the existing copy
	// came from the same source URL, instead of writing a -src duplicate.
	// Used for the project-local catalog, which the project owns.
	ReplaceSameOrigin bool
}

// Import writes the selected findings into CatalogDir.
func Import(opts ImportOptions) (ImportReport, error) {
	report := ImportReport{
		Written: []Imported{},
		Skipped: []string{},
		Renamed: map[string]string{},
		ByType:  map[string]int{},
	}
	if strings.TrimSpace(opts.CatalogDir) == "" {
		return report, fmt.Errorf("catalog directory is required")
	}
	if opts.Root == "" {
		return report, fmt.Errorf("repository root is required")
	}
	// IDs must stay unique across the whole catalog: two findings from
	// different type directories can share a name and would otherwise produce
	// a catalog that cannot be loaded at all.
	used := map[string]bool{}
	existing, err := catalog.NewFS(opts.CatalogDir)
	if err != nil {
		return report, err
	}
	list, err := existing.List(context.Background(), domain.ListFilter{})
	if err != nil {
		return report, err
	}
	for _, r := range list {
		used[r.Manifest.ID] = true
	}
	var bulkFindings []Finding
	for _, f := range opts.Findings {
		var err error
		switch f.Kind {
		case "skill", "hook", "plugin", "mcp":
			bulkFindings = append(bulkFindings, f)
		case "manifest":
			err = importManifest(opts, f, &report, used)
		case "agent", "command":
			err = importMarkdown(opts, f, &report, used)
		case "rule", "workflow", "script":
			err = importFileResource(opts, f, &report, used)
		default:
			err = fmt.Errorf("unsupported finding kind %q", f.Kind)
		}
		if err != nil {
			return report, err
		}
	}
	if len(bulkFindings) > 0 {
		if err := importBulk(opts, bulkFindings, &report); err != nil {
			return report, err
		}
	}
	return report, nil
}

func originFor(opts ImportOptions, f Finding) domain.Origin {
	return domain.Origin{
		Catalog:  opts.Source.Name(),
		Path:     f.Path,
		URL:      opts.Source.Raw,
		Revision: opts.Revision,
	}
}

func importManifest(opts ImportOptions, f Finding, report *ImportReport, used map[string]bool) error {
	dir := filepath.Join(opts.Root, filepath.FromSlash(f.Path))
	r, err := manifest.LoadResource(dir)
	if err != nil {
		return err
	}
	r.Origin = originFor(opts, f)
	return writeResource(opts, r, report, used)
}

func importMarkdown(opts ImportOptions, f Finding, report *ImportReport, used map[string]bool) error {
	p := filepath.Join(opts.Root, filepath.FromSlash(f.Path))
	var r domain.Resource
	var err error
	switch f.Kind {
	case "agent":
		r, err = importer.FromAgentMD(p, f.Category)
	case "command":
		r, err = importer.FromCommandMD(p, f.Category)
	}
	if err != nil {
		return err
	}
	r.Origin = originFor(opts, f)
	return writeResource(opts, r, report, used)
}

// importFileResource wraps a single Markdown/script file as a canonical
// resource (rules, workflows and scripts have no dedicated importer).
func importFileResource(opts ImportOptions, f Finding, report *ImportReport, used map[string]bool) error {
	p := filepath.Join(opts.Root, filepath.FromSlash(f.Path))
	data, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	name := path.Base(f.Path)
	desc := f.Desc
	if desc == "" {
		desc = "Imported " + f.Kind + " " + f.ID
	}
	r := domain.Resource{
		Manifest: domain.Manifest{
			ID: f.ID, Name: f.Name, Version: "0.1.0", Type: f.Type,
			Category: f.Category, Description: desc, Tags: []string{f.Kind},
			Files: []string{name},
		},
		Content: domain.Content{Body: string(data), Files: map[string][]byte{name: data}},
		Origin:  originFor(opts, f),
	}
	return writeResource(opts, r, report, used)
}

// importBulk stages skills and automation bundles in the layout the bulk
// importer understands, then runs it once.
func importBulk(opts ImportOptions, findings []Finding, report *ImportReport) error {
	staging, err := os.MkdirTemp("", "bagent-stage-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	used := map[string]map[string]bool{}
	for _, f := range findings {
		src := filepath.Join(opts.Root, filepath.FromSlash(f.Path))
		switch f.Kind {
		case "skill":
			dst := filepath.Join(staging, "skills", uniqueName(used, "skills", f.ID))
			if err := copyTree(filepath.Dir(src), dst); err != nil {
				return err
			}
		case "hook":
			if err := copyTree(src, filepath.Join(staging, "hooks")); err != nil {
				return err
			}
		case "plugin":
			if err := copyTree(src, filepath.Join(staging, "plugins")); err != nil {
				return err
			}
		case "mcp":
			name := uniqueName(used, "mcp", strings.TrimPrefix(f.ID, "."))
			dst := filepath.Join(staging, "mcp-configs", name+".json")
			if err := copyFile(src, dst); err != nil {
				return err
			}
		}
	}
	br, err := bulk.Run(bulk.Options{
		Sources: []bulk.Source{{
			Name: opts.Source.Name() + ":selection", Root: staging,
			URL: opts.Source.Raw, Revision: opts.Revision,
		}},
		OutputDir: opts.CatalogDir,
		Category:  opts.Category,
		Flat:      opts.Flat,
		DryRun:    opts.DryRun,
	})
	if err != nil {
		return err
	}
	for _, id := range br.Written {
		report.Written = append(report.Written, Imported{ID: id})
	}
	report.Skipped = append(report.Skipped, br.Skipped...)
	for k, v := range br.Renamed {
		report.Renamed[k] = v
	}
	for k, v := range br.ByType {
		report.ByType[k] += v
	}
	return nil
}

// writeResource places one resource in the catalog. Identical resources are
// skipped and ID collisions are renamed with the source repo suffix.
func writeResource(opts ImportOptions, r domain.Resource, report *ImportReport, used map[string]bool) error {
	if r.Manifest.ID == "" {
		return fmt.Errorf("resource has no id")
	}
	category := opts.Category
	if category == "" {
		category = r.Manifest.Category
	}
	if category == "" {
		category = "general"
	}
	baseID := r.Manifest.ID
	if !validation.ValidID(baseID) {
		return fmt.Errorf("resource id %q must match the catalog id pattern", baseID)
	}
	suffix := meta.NormalizeID(opts.Source.Repo)
	if suffix == "" {
		suffix = "remote"
	}
	id := baseID
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			if attempt == 1 {
				id = baseID + "-" + suffix
			} else {
				id = fmt.Sprintf("%s-%s-%d", baseID, suffix, attempt)
			}
		}
		rel := filepath.ToSlash(filepath.Join(category, r.Manifest.Type.Plural(), id))
		if opts.Flat {
			rel = filepath.ToSlash(filepath.Join(r.Manifest.Type.Plural(), id))
		}
		target := filepath.Join(opts.CatalogDir, filepath.FromSlash(rel))
		_, statErr := os.Stat(target)
		if statErr != nil && !os.IsNotExist(statErr) {
			return statErr
		}
		exists := statErr == nil
		if exists {
			if sameResource(target, r) {
				report.Skipped = append(report.Skipped, rel+" already exists with identical content")
				return nil
			}
			if opts.ReplaceSameOrigin && sameOrigin(target, r.Origin) {
				// Re-fetching from the same source updates the resource in
				// place instead of creating a -src duplicate.
				r.Manifest.ID = id
				r.Manifest.Category = category
				if !opts.DryRun {
					// Replace atomically: stage next to the target first so
					// a failed save cannot destroy the previous version.
					tmp := target + ".tmp"
					if err := os.RemoveAll(tmp); err != nil {
						return err
					}
					if err := manifest.SaveResource(tmp, r); err != nil {
						_ = os.RemoveAll(tmp)
						return err
					}
					if err := os.RemoveAll(target); err != nil {
						return err
					}
					if err := os.Rename(tmp, target); err != nil {
						return err
					}
				}
				report.Written = append(report.Written, Imported{ID: id, Type: string(r.Manifest.Type), Category: category, Path: rel})
				report.ByType[string(r.Manifest.Type)]++
				return nil
			}
		}
		if exists || used[id] {
			continue
		}
		r.Manifest.ID = id
		r.Manifest.Category = category
		if !opts.DryRun {
			if err := manifest.SaveResource(target, r); err != nil {
				return err
			}
		}
		used[id] = true
		if id != baseID {
			report.Renamed[baseID] = id
		}
		report.Written = append(report.Written, Imported{ID: id, Type: string(r.Manifest.Type), Category: category, Path: rel})
		report.ByType[string(r.Manifest.Type)]++
		return nil
	}
}

// sameOrigin reports whether the resource in dir was imported from the same
// source URL as origin.
func sameOrigin(dir string, origin domain.Origin) bool {
	if origin.URL == "" {
		return false
	}
	src, err := manifest.LoadSource(dir)
	return err == nil && src.URL == origin.URL
}

func sameResource(dir string, r domain.Resource) bool {
	existing, err := manifest.LoadResource(dir)
	if err != nil || existing.Manifest.Type != r.Manifest.Type {
		return false
	}
	if len(existing.Content.Files) != len(r.Content.Files) {
		return false
	}
	for name, data := range r.Content.Files {
		if !bytes.Equal(existing.Content.Files[name], data) {
			return false
		}
	}
	return true
}

func uniqueName(used map[string]map[string]bool, area, base string) string {
	base = meta.NormalizeID(base)
	if base == "" {
		base = "resource"
	}
	if used[area] == nil {
		used[area] = map[string]bool{}
	}
	name := base
	for n := 2; used[area][name]; n++ {
		name = fmt.Sprintf("%s-%d", base, n)
	}
	used[area][name] = true
	return name
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if p != src && discovery.SkipDir(d.Name()) {
				return fs.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil // skip symlinks and special files
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(src); err == nil && info.Mode()&0o111 != 0 {
		mode = 0o755
	}
	return os.WriteFile(dst, data, mode)
}

func (r ImportReport) WrittenIDs() []string {
	ids := make([]string, 0, len(r.Written))
	for _, item := range r.Written {
		ids = append(ids, item.ID)
	}
	sort.Strings(ids)
	return ids
}
