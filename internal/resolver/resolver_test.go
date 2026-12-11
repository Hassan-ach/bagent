package resolver

import (
	"context"
	"errors"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
)

func res(id, version string, deps ...domain.Dependency) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id, Version: version, Type: domain.TypeSkill,
			Category: "general", Description: id, Files: []string{"SKILL.md"},
			Dependencies: deps,
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{
				{Name: "opencode", Strategy: domain.StrategyNative},
			}},
		},
		Content: domain.Content{Body: "# " + id, Files: map[string][]byte{"SKILL.md": []byte("# " + id)}},
		Origin:  domain.Origin{Catalog: "test", Checksum: "sum-" + id},
	}
}

func dep(id, constraint string) domain.Dependency {
	return domain.Dependency{ID: id, Constraint: constraint}
}

func TestResolveAddsTransitiveDependencies(t *testing.T) {
	c := testcatalog.NewMemory(
		res("a", "0.1.0", dep("b", ">=0.1.0"), dep("c", ">=0.1.0")),
		res("b", "0.1.0", dep("c", ">=0.1.0")),
		res("c", "0.1.0"),
	)
	p, err := New().Resolve(context.Background(), []string{"a"}, nil, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Actions) != 3 {
		t.Fatalf("actions = %+v", p.Actions)
	}
	order := map[string]int{}
	for i, a := range p.Actions {
		order[a.ID] = i
	}
	if !(order["c"] < order["b"] && order["b"] < order["a"]) {
		t.Fatalf("dependencies must precede dependents: %+v", p.Actions)
	}
	if p.Reasons["b"][0] != "direct:a" {
		t.Fatalf("reasons = %+v", p.Reasons)
	}
}

func TestResolveDetectsCycle(t *testing.T) {
	c := testcatalog.NewMemory(res("a", "0.1.0", dep("b", "")), res("b", "0.1.0", dep("a", "")))
	_, err := New().Resolve(context.Background(), []string{"a"}, nil, c)
	if !errors.Is(err, domain.ErrCycle) {
		t.Fatalf("expected ErrCycle, got %v", err)
	}
}

func TestResolveDetectsVersionConflict(t *testing.T) {
	c := testcatalog.NewMemory(res("a", "0.1.0", dep("b", ">=2.0.0")), res("b", "0.1.0"))
	_, err := New().Resolve(context.Background(), []string{"a"}, nil, c)
	if !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("expected ErrVersionConflict, got %v", err)
	}
}

func TestResolveSkipsInstalled(t *testing.T) {
	c := testcatalog.NewMemory(res("a", "0.1.0"))
	installed := []domain.InstalledEntry{{ID: "a", Version: "0.1.0", Direct: true}}
	p, err := New().Resolve(context.Background(), []string{"a"}, installed, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Actions) != 1 || p.Actions[0].Kind != domain.ActionKeep {
		t.Fatalf("actions = %+v", p.Actions)
	}
}

func TestCanRemoveFindsDependents(t *testing.T) {
	r := New()
	cfg := domain.ProjectConfig{Resources: []domain.SelectedResource{
		{ID: "a", Direct: true, Dependencies: []string{"b"}},
		{ID: "b", Direct: true},
	}}
	deps, err := r.CanRemove(context.Background(), "b", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 1 || deps[0] != "a" {
		t.Fatalf("dependents = %v", deps)
	}
	deps, err = r.CanRemove(context.Background(), "missing", cfg)
	if err != nil || len(deps) != 0 {
		t.Fatalf("unexpected dependents: %v, %v", deps, err)
	}
}
