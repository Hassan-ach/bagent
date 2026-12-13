package lifecycle

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
)

func TestUpdatePlanExplicitIDFilterMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{
		{ID: "a", Direct: true}, {ID: "b", Direct: true},
	}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0"},
		"b": {ID: "b", Version: "0.1.0"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.1.0"), resource("b", "0.1.0")), noopInstaller{}, root)
	plan, err := m.UpdatePlan(context.Background(), []string{"b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 {
		t.Fatalf("actions = %+v, want only b", plan.Actions)
	}
	if a := plan.Actions[0]; a.ID != "b" || a.Kind != domain.ActionKeep || a.From != "0.1.0" || a.To != "0.1.0" {
		t.Fatalf("action = %+v", a)
	}
}

func TestUpdatePlanNotLockedMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	writeState(t, root, cfg, domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{}})
	m := New(testcatalog.NewMemory(resource("a", "0.1.0")), noopInstaller{}, root)
	plan, err := m.UpdatePlan(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != domain.ActionAdd || plan.Actions[0].Because != "not locked" {
		t.Fatalf("actions = %+v", plan.Actions)
	}
}

func TestUpdatePlanDowngradeMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.3.0"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.1.0")), noopInstaller{}, root)
	plan, err := m.UpdatePlan(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Kind != domain.ActionDowngrade {
		t.Fatalf("actions = %+v", plan.Actions)
	}
	if plan.Actions[0].From != "0.3.0" || plan.Actions[0].To != "0.1.0" {
		t.Fatalf("action = %+v", plan.Actions[0])
	}
}

func TestUpdatePlanMissingCatalogResourceMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "missing", Direct: true}}}
	writeState(t, root, cfg, domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{}})
	m := New(testcatalog.NewMemory(), noopInstaller{}, root)
	// Removed catalog resources are left for doctor to report.
	plan, err := m.UpdatePlan(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 0 {
		t.Fatalf("actions = %+v", plan.Actions)
	}
}

func TestSyncPlanVersionSkewMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0"},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(resource("a", "0.2.0")), noopInstaller{}, root)
	plan, err := m.SyncPlan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Actions) != 1 {
		t.Fatalf("actions = %+v", plan.Actions)
	}
	a := plan.Actions[0]
	if a.Kind != domain.ActionUpgrade || a.From != "0.1.0" || a.To != "0.2.0" || a.Because != "version skew" {
		t.Fatalf("action = %+v", a)
	}
}

func TestSyncPlanCatalogErrorMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{{ID: "missing", Direct: true}}}
	writeState(t, root, cfg, domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{}})
	m := New(testcatalog.NewMemory(), noopInstaller{}, root)
	if _, err := m.SyncPlan(context.Background()); err == nil {
		t.Fatal("expected catalog error")
	}
}

func TestDoctorMissingAdapterMore(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Harnesses: []string{"opencode", "claude"}}
	writeState(t, root, cfg, domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{}})
	m := New(testcatalog.NewMemory(), noopInstaller{}, root)
	m.SetAdapters([]string{"opencode"})
	issues, err := m.Doctor(context.Background(), []string{"opencode", "claude"})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 {
		t.Fatalf("issues = %+v, want one missing adapter", issues)
	}
	if issues[0].Kind != IssueMissingAdapter || issues[0].ID != "claude" {
		t.Fatalf("issue = %+v", issues[0])
	}
}

func TestDoctorSortsIssuesMore(t *testing.T) {
	root := t.TempDir()
	relPath := ".agents/skills/a/SKILL.md"
	absPath := filepath.Join(t.TempDir(), "abs.md")
	if err := os.MkdirAll(filepath.Join(root, ".agents", "skills", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, relPath), []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absPath, []byte("absolute"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := domain.ProjectConfig{Version: 1, Resources: []domain.SelectedResource{
		{ID: "zeta", Direct: true}, {ID: "alpha", Direct: true},
	}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"a": {ID: "a", Version: "0.1.0", Files: []domain.LockedFile{{Path: relPath, SHA256: "expected"}}},
		"b": {ID: "b", Version: "0.1.0", Files: []domain.LockedFile{{Path: absPath, SHA256: "expected"}}},
		"c": {ID: "c", Version: "0.1.0", Files: []domain.LockedFile{{Path: ".agents/skills/c/missing.md", SHA256: "expected"}}},
	}}
	writeState(t, root, cfg, lock)
	m := New(testcatalog.NewMemory(), noopInstaller{}, root)
	m.SetAdapters([]string{"opencode"})
	issues, err := m.Doctor(context.Background(), []string{"opencode", "claude"})
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		kind IssueKind
		id   string
	}{
		{IssueMissingAdapter, "claude"},
		{IssueMissingFile, "c"},
		{IssueMissingResource, "alpha"},
		{IssueMissingResource, "zeta"},
		{IssueModifiedFile, "a"},
		{IssueModifiedFile, "b"},
	}
	if len(issues) != len(want) {
		t.Fatalf("issues = %+v, want %d", issues, len(want))
	}
	for i, w := range want {
		if issues[i].Kind != w.kind || issues[i].ID != w.id {
			t.Fatalf("issues[%d] = %+v, want kind %q id %q", i, issues[i], w.kind, w.id)
		}
	}
}

func TestDoctorLoadErrorMore(t *testing.T) {
	m := New(testcatalog.NewMemory(), noopInstaller{}, t.TempDir())
	if _, err := m.Doctor(context.Background(), nil); err == nil {
		t.Fatal("expected load error")
	}
}

func TestCompareOrderingMore(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.3", "1.10.0", -1},
		{"2.0.0", "1.9.9", 1},
		{"0.1.0", "0.1.1", -1},
		{"0.2.0", "0.1.9", 1},
		{"0.1.0", "0.2.0", -1},
		{"1.0.0", "0.9.9", 1},
	}
	for _, tt := range tests {
		if got := compare(tt.a, tt.b); got != tt.want {
			t.Errorf("compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestRootedPathsMore(t *testing.T) {
	if got := rooted("/project", ""); got != "/project" {
		t.Errorf("rooted empty = %q", got)
	}
	if got := rooted("/project", "rel/file.md"); got != "/project/rel/file.md" {
		t.Errorf("rooted relative = %q", got)
	}
	if got := rooted("/project", "/abs/file.md"); got != "/abs/file.md" {
		t.Errorf("rooted absolute = %q", got)
	}
}

func TestLoadErrorsMore(t *testing.T) {
	m := New(testcatalog.NewMemory(), noopInstaller{}, t.TempDir())
	if _, err := m.UpdatePlan(context.Background(), nil); err == nil {
		t.Fatal("UpdatePlan: expected load error")
	}
	if _, err := m.SyncPlan(context.Background()); err == nil {
		t.Fatal("SyncPlan: expected load error")
	}
}

// A missing lockfile is a real problem: the installer can no longer prove which
// paths it owns, so doctor must report it instead of saying everything is OK.
func TestDoctorReportsMissingLockfile(t *testing.T) {
	root := t.TempDir()
	cfg := domain.ProjectConfig{Version: 1, Harnesses: []string{"opencode"}, Resources: []domain.SelectedResource{{ID: "a", Direct: true}}}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{"a": {ID: "a", Version: "0.1.0"}}}
	writeState(t, root, cfg, lock)
	if err := os.Remove(filepath.Join(root, ".agents", "bagent.lock.json")); err != nil {
		t.Fatal(err)
	}
	entries := []domain.InstalledEntry{{ID: "a", Version: "0.1.0", Files: []string{".agents/skills/a/SKILL.md"}}}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".agents", "manifest.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(testcatalog.NewMemory(resource("a", "0.1.0")), noopInstaller{}, root)
	issues, err := m.Doctor(context.Background(), []string{"opencode"})
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range issues {
		if issue.Kind == IssueMissingLockfile {
			return
		}
	}
	t.Fatalf("missing-lockfile issue not reported: %+v", issues)
}
