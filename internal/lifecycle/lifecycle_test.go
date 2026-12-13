package lifecycle

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
	"gopkg.in/yaml.v3"
)

type noopInstaller struct{}

func (noopInstaller) Apply(context.Context, domain.InstallPlan, domain.ProjectConfig) (domain.ApplyResult, error) {
	return domain.ApplyResult{}, nil
}
func (noopInstaller) Preview(context.Context, domain.InstallPlan) (string, error) { return "", nil }

func resource(id, version string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id, Version: version, Type: domain.TypeSkill,
			Category: "general", Description: id, Files: []string{"SKILL.md"},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{{Name: "opencode", Strategy: domain.StrategyNative}}},
		},
		Content: domain.Content{Body: "# " + id, Files: map[string][]byte{"SKILL.md": []byte("# " + id)}},
		Origin:  domain.Origin{Catalog: "test", Checksum: "sum-" + version},
	}
}

func TestUpdatePlanDetectsNewVersions(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0", Checksum: "old"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.2.0")), noopInstaller{}, root)
	plan, err := m.UpdatePlan(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != domain.ActionUpgrade {
		t.Fatalf("plan = %+v", plan.Actions)
	}
	if plan.Actions[0].From != "0.1.0" || plan.Actions[0].To != "0.2.0" {
		t.Fatalf("action = %+v", plan.Actions[0])
	}
}

func TestSyncPlanReconcilesConfigAndLock(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{
		{ID: "a", Direct: true}, {ID: "b", Direct: true},
	}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0", Checksum: "old"},
		"c": {ID: "c", Version: "0.1.0", Checksum: "old"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.1.0"), resource("b", "0.1.0")), noopInstaller{}, root)
	plan, err := m.SyncPlan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]domain.ActionKind{}
	for _, a := range plan.Actions {
		kinds[a.ID] = a.Kind
	}
	if kinds["a"] != domain.ActionKeep || kinds["b"] != domain.ActionAdd || kinds["c"] != domain.ActionRemove {
		t.Fatalf("unexpected plan: %+v", plan.Actions)
	}
}

func TestDoctorReportsIssues(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Harnesses: []string{"opencode"}, Resources: []domain.SelectedResource{
		{ID: "missing", Direct: true}, {ID: "a", Direct: true},
	}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0", Checksum: "sum-0.1.0", Files: []domain.LockedFile{{Path: ".agents/skills/a/SKILL.md", SHA256: "abc"}}},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.1.0")), noopInstaller{}, root)
	issues, err := m.Doctor(context.Background(), []string{"opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) == 0 {
		t.Fatal("expected issues")
	}
	foundMissing, foundFile := false, false
	for _, issue := range issues {
		if issue.Kind == IssueMissingResource {
			foundMissing = true
		}
		if issue.Kind == IssueMissingFile {
			foundFile = true
		}
	}
	if !foundMissing || !foundFile {
		t.Fatalf("issues = %+v", issues)
	}
}

func writeState(t *testing.T, root string, cfg domain.ProjectConfig, lock domain.Lockfile) {
	t.Helper()
	agents := filepath.Join(root, ".agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgData, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "config.yaml"), cfgData, 0o644); err != nil {
		t.Fatal(err)
	}
	lockData, err := json.Marshal(lock)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "bagent.lock.json"), lockData, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUpdatePlanSkipsMissingCatalogResource(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}, {ID: "gone", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a":    {ID: "a", Version: "0.1.0"},
		"gone": {ID: "gone", Version: "0.1.0"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.2.0")), noopInstaller{}, root)

	plan, err := m.UpdatePlan(context.Background(), nil)
	if err != nil {
		t.Fatalf("update of everything should tolerate a missing catalog resource: %v", err)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].ID != "a" {
		t.Fatalf("plan = %+v", plan.Actions)
	}
	if _, err := m.UpdatePlan(context.Background(), []string{"gone"}); err == nil {
		t.Fatal("explicitly requesting a missing resource should error")
	}
}

func TestSyncPlanMarksDowngrade(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.2.0"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.1.0")), noopInstaller{}, root)
	plan, err := m.SyncPlan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != domain.ActionDowngrade {
		t.Fatalf("plan = %+v", plan.Actions)
	}
}
