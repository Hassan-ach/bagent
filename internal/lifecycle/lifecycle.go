// Package lifecycle implements update planning, synchronization and doctor
// diagnostics for installed projects.
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sort"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/hash"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
)

// IssueKind classifies a doctor finding.
type IssueKind string

const (
	IssueMissingResource IssueKind = "missing-resource"
	IssueMissingFile     IssueKind = "missing-file"
	IssueModifiedFile    IssueKind = "modified-file"
	IssueMissingAdapter  IssueKind = "missing-adapter"
	IssueInvalidVersion  IssueKind = "invalid-version"
	IssueMissingLockfile IssueKind = "missing-lockfile"
)

// Issue is one doctor finding.
type Issue struct {
	Kind    IssueKind `json:"kind"`
	ID      string    `json:"id"`
	Path    string    `json:"path,omitempty"`
	Message string    `json:"message"`
}

// Manager plans updates, syncs and diagnostics for one project root.
type Manager struct {
	catalog    domain.Catalog
	installer  domain.Installer
	root       string
	registered map[string]bool
	log        logging.Logger
}

// New creates a lifecycle manager.
func New(c domain.Catalog, inst domain.Installer, root string) *Manager {
	return &Manager{catalog: c, installer: inst, root: root, registered: map[string]bool{}}
}

// SetLogger sets the structured logger for the lifecycle manager.
func (m *Manager) SetLogger(l logging.Logger) { m.log = l }

// SetAdapters records the registered adapter names for doctor checks.
func (m *Manager) SetAdapters(names []string) {
	m.registered = map[string]bool{}
	for _, n := range names {
		m.registered[n] = true
	}
}

func (m *Manager) load() (domain.ProjectConfig, domain.Lockfile, error) {
	agents := agentsPath(m.root)
	cfg, err := manifest.LoadProject(agents + "/config.yaml")
	if err != nil {
		return cfg, domain.Lockfile{}, err
	}
	lock, err := manifest.LoadLockfile(agents + "/bagent.lock.json")
	if err != nil {
		return cfg, lock, err
	}
	return cfg, lock, nil
}

func agentsPath(root string) string { return root + "/.agents" }

// UpdatePlan compares locked versions with the catalog for the selected IDs.
func (m *Manager) UpdatePlan(ctx context.Context, ids []string) (domain.InstallPlan, error) {
	cfg, lock, err := m.load()
	if err != nil {
		return domain.InstallPlan{}, err
	}
	wanted := map[string]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{}, Reasons: map[string][]string{}}
	for _, sel := range cfg.Resources {
		if len(ids) > 0 && !wanted[sel.ID] {
			continue
		}
		r, err := m.catalog.Get(ctx, sel.ID)
		if err != nil {
			// A resource removed from the catalog is doctor's missing-resource
			// issue; an update of everything else should still proceed. An
			// explicitly requested ID stays an error.
			if errors.Is(err, domain.ErrNotFound) && !wanted[sel.ID] {
				continue
			}
			return domain.InstallPlan{}, err
		}
		locked, ok := lock.Resources[sel.ID]
		if !ok {
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionAdd, ID: sel.ID, To: r.Manifest.Version, Because: "not locked"})
			continue
		}
		if locked.Version == r.Manifest.Version {
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionKeep, ID: sel.ID, From: locked.Version, To: r.Manifest.Version})
			continue
		}
		kind := domain.ActionUpgrade
		if compare(r.Manifest.Version, locked.Version) < 0 {
			kind = domain.ActionDowngrade
		}
		plan.Actions = append(plan.Actions, domain.PlanAction{Kind: kind, ID: sel.ID, From: locked.Version, To: r.Manifest.Version, Because: "catalog version differs"})
	}
	if len(ids) > 0 {
		planned := map[string]bool{}
		for _, action := range plan.Actions {
			planned[action.ID] = true
		}
		for _, id := range ids {
			if !planned[id] {
				return plan, fmt.Errorf("resource %s is not installed", id)
			}
		}
	}
	return plan, nil
}

func compare(a, b string) int {
	parse := func(s string) [3]int {
		var out [3]int
		fmt.Sscanf(s, "%d.%d.%d", &out[0], &out[1], &out[2])
		return out
	}
	x, y := parse(a), parse(b)
	for i := range x {
		if x[i] < y[i] {
			return -1
		}
		if x[i] > y[i] {
			return 1
		}
	}
	return 0
}

// SyncPlan reconciles desired configuration with the lockfile state.
func (m *Manager) SyncPlan(ctx context.Context) (domain.InstallPlan, error) {
	cfg, lock, err := m.load()
	if err != nil {
		return domain.InstallPlan{}, err
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{}, Reasons: map[string][]string{}}
	desired := map[string]domain.SelectedResource{}
	for _, sel := range cfg.Resources {
		desired[sel.ID] = sel
	}
	for _, sel := range cfg.Resources {
		r, err := m.catalog.Get(ctx, sel.ID)
		if err != nil {
			return domain.InstallPlan{}, err
		}
		locked, ok := lock.Resources[sel.ID]
		if !ok {
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionAdd, ID: sel.ID, To: r.Manifest.Version, Because: "missing from lockfile"})
			continue
		}
		if locked.Version == r.Manifest.Version {
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionKeep, ID: sel.ID, From: locked.Version, To: r.Manifest.Version})
		} else {
			kind := domain.ActionUpgrade
			if compare(r.Manifest.Version, locked.Version) < 0 {
				kind = domain.ActionDowngrade
			}
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: kind, ID: sel.ID, From: locked.Version, To: r.Manifest.Version, Because: "version skew"})
		}
	}
	for id, locked := range lock.Resources {
		if _, ok := desired[id]; !ok {
			plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionRemove, ID: id, From: locked.Version, Because: "not selected"})
		}
	}
	sort.Slice(plan.Actions, func(i, j int) bool { return plan.Actions[i].ID < plan.Actions[j].ID })
	return plan, nil
}

// Doctor reports missing resources, missing or modified managed files, and
// unregistered harness adapters.
func (m *Manager) Doctor(ctx context.Context, harnesses []string) ([]Issue, error) {
	cfg, lock, err := m.load()
	if err != nil {
		return nil, err
	}
	var issues []Issue
	lockPath := agentsPath(m.root) + "/" + manifest.LockFile
	_, statErr := os.Stat(lockPath)
	if errors.Is(statErr, fs.ErrNotExist) || (statErr == nil && len(lock.Resources) == 0 && len(cfg.Resources) > 0) {
		issues = append(issues, Issue{Kind: IssueMissingLockfile, Path: ".agents/" + manifest.LockFile, Message: "lockfile is missing or empty; run bagent sync to rebuild it"})
	}
	for _, sel := range cfg.Resources {
		if _, err := m.catalog.Get(ctx, sel.ID); err != nil {
			issues = append(issues, Issue{Kind: IssueMissingResource, ID: sel.ID, Message: "resource is not in the catalog"})
		}
	}
	for _, h := range harnesses {
		if !m.registered[h] {
			issues = append(issues, Issue{Kind: IssueMissingAdapter, ID: h, Message: "harness adapter is not registered"})
		}
	}
	for id, locked := range lock.Resources {
		for _, f := range locked.Files {
			path := rooted(m.root, f.Path)
			actual, err := hash.File(path)
			if err != nil {
				issues = append(issues, Issue{Kind: IssueMissingFile, ID: id, Path: f.Path, Message: "managed file is missing"})
				continue
			}
			if actual != f.SHA256 {
				issues = append(issues, Issue{Kind: IssueModifiedFile, ID: id, Path: f.Path, Message: "managed file was modified"})
			}
		}
	}
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Kind == issues[j].Kind {
			return issues[i].ID+issues[i].Path < issues[j].ID+issues[j].Path
		}
		return issues[i].Kind < issues[j].Kind
	})
	return issues, nil
}

func rooted(root, rel string) string {
	if rel == "" {
		return root
	}
	if rel[0] == '/' {
		return rel
	}
	return root + "/" + rel
}
