// Package resolver turns desired resource IDs into deterministic install
// plans with transitive dependencies, cycle detection and version checks.
package resolver

import (
	"context"
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/semver"
)

// Resolver implements domain.Resolver.
type Resolver struct{}

var _ domain.Resolver = (*Resolver)(nil)

// New creates a resolver.
func New() *Resolver { return &Resolver{} }

// Resolve builds a plan where dependencies appear before their dependents.
func (r *Resolver) Resolve(ctx context.Context, ids []string, installed []domain.InstalledEntry, c domain.Catalog) (domain.InstallPlan, error) {
	plan := domain.InstallPlan{
		Actions: []domain.PlanAction{},
		Reasons: map[string][]string{},
	}
	current := make(map[string]domain.InstalledEntry, len(installed))
	for _, e := range installed {
		current[e.ID] = e
	}
	state := map[string]int{}
	var visit func(id, parent string) error
	visit = func(id, parent string) error {
		switch state[id] {
		case 1:
			return fmt.Errorf("%w: %s", domain.ErrCycle, id)
		case 2:
			return nil
		}
		state[id] = 1
		res, err := c.Get(ctx, id)
		if err != nil {
			return fmt.Errorf("resolve %s: %w", id, err)
		}
		deps := append([]domain.Dependency(nil), res.Manifest.Dependencies...)
		sort.Slice(deps, func(i, j int) bool { return deps[i].ID < deps[j].ID })
		for _, d := range deps {
			depRes, err := c.Get(ctx, d.ID)
			if err != nil {
				if d.Optional {
					continue
				}
				return fmt.Errorf("resolve %s dependency %s: %w", id, d.ID, err)
			}
			if d.Constraint != "" {
				ok, err := semver.Matches(depRes.Manifest.Version, d.Constraint)
				if err != nil {
					return fmt.Errorf("%w: %s requires %s %s: %v", domain.ErrVersionConflict, id, d.ID, d.Constraint, err)
				}
				if !ok {
					return fmt.Errorf("%w: %s requires %s %s, catalog has %s", domain.ErrVersionConflict, id, d.ID, d.Constraint, depRes.Manifest.Version)
				}
			}
			reason := "direct:" + id
			if parent != "" {
				reason = "transitive:" + parent + ":" + id
			}
			plan.Reasons[d.ID] = append(plan.Reasons[d.ID], reason)
			if err := visit(d.ID, id); err != nil {
				return err
			}
		}
		state[id] = 2
		action := domain.PlanAction{ID: id, To: res.Manifest.Version}
		if e, ok := current[id]; ok {
			switch {
			case e.Version == res.Manifest.Version:
				action.Kind = domain.ActionKeep
				action.From = e.Version
				action.Because = "already installed"
			case semver.Compare(res.Manifest.Version, e.Version) > 0:
				action.Kind = domain.ActionUpgrade
				action.From = e.Version
				action.Because = "catalog has a newer version"
			default:
				action.Kind = domain.ActionDowngrade
				action.From = e.Version
				action.Because = "selected version is older"
			}
		} else {
			action.Kind = domain.ActionAdd
			if parent == "" {
				action.Because = "direct selection"
			} else {
				action.Because = "dependency of " + parent
			}
		}
		plan.Actions = append(plan.Actions, action)
		return nil
	}
	for _, id := range ids {
		if err := visit(id, ""); err != nil {
			return domain.InstallPlan{}, err
		}
	}
	return plan, nil
}

// CanRemove returns the IDs that depend on id, including transitive dependents.
func (r *Resolver) CanRemove(_ context.Context, id string, cfg domain.ProjectConfig) ([]string, error) {
	dependents := map[string]bool{}
	queue := []string{id}
	seen := map[string]bool{id: true}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, sel := range cfg.Resources {
			for _, d := range sel.Dependencies {
				if d != current || seen[sel.ID] {
					continue
				}
				seen[sel.ID] = true
				dependents[sel.ID] = true
				queue = append(queue, sel.ID)
			}
		}
	}
	out := make([]string, 0, len(dependents))
	for dep := range dependents {
		out = append(out, dep)
	}
	sort.Strings(out)
	return out, nil
}
