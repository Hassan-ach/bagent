package installer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
)

// newInstaller builds an installer with a registry for tests.
func newInstaller(c domain.Catalog, root string, list ...domain.Adapter) *Installer {
	reg, err := adapters.NewRegistry(list...)
	if err != nil {
		panic(err)
	}
	return New(c, root, reg)
}

func testResource(id string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id, Version: "0.1.0", Type: domain.TypeSkill,
			Category: "general", Description: id, Files: []string{"SKILL.md", "refs/note.txt"},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{{Name: "opencode", Strategy: domain.StrategyNative}}},
		},
		Content: domain.Content{Body: "# " + id, Files: map[string][]byte{
			"SKILL.md":      []byte("# " + id),
			"refs/note.txt": []byte("note"),
		}},
		Origin: domain.Origin{Catalog: "test", Checksum: "sum-" + id},
	}
}

type stubAdapter struct{}

func (stubAdapter) Name() string { return "stub" }

func (s stubAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}

func (s stubAdapter) Render(_ context.Context, r domain.Resource, _ domain.RenderConfig) ([]domain.OutputFile, error) {
	return []domain.OutputFile{{
		Path: "AGENTS.md", Data: []byte("# " + r.Manifest.ID + "\n"), Mode: 0o644, Managed: true,
	}}, nil
}

func testConfig(root string, ids ...string) domain.ProjectConfig {
	cfg := domain.ProjectConfig{Version: 1, Project: "test", Conflict: domain.ConflictFail, Harnesses: []string{"stub"}}
	for _, id := range ids {
		cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
	}
	return cfg
}

func TestApplyWritesCanonicalFilesAndRecords(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo", To: "0.1.0"}}}
	result, err := i.Apply(context.Background(), plan, testConfig(root, "demo"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Installed) != 1 || result.Installed[0].ID != "demo" {
		t.Fatalf("installed = %+v", result.Installed)
	}
	if result.Changed != 1 || result.Rendered != 1 {
		t.Fatalf("changed/rendered = %d/%d, want 1/1", result.Changed, result.Rendered)
	}
	for _, rel := range []string{
		".agents/skills/demo/SKILL.md",
		".agents/skills/demo/refs/note.txt",
		".agents/config.yaml",
		".agents/manifest.json",
		".agents/bagent.lock.json",
		"AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	body, err := os.ReadFile(filepath.Join(root, ".agents/skills/demo/SKILL.md"))
	if err != nil || string(body) != "# demo" {
		t.Fatalf("body = %q, %v", body, err)
	}

	// Re-applying the identical plan is a no-op, including harness output.
	again, err := i.Apply(context.Background(), plan, testConfig(root, "demo"))
	if err != nil {
		t.Fatal(err)
	}
	if again.Changed != 0 || again.Rendered != 0 {
		t.Fatalf("changed/rendered on no-op = %d/%d", again.Changed, again.Rendered)
	}
}

func TestApplyRefusesToOverwriteModifiedManagedFile(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	cfg := testConfig(root, "demo")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo"}}}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".agents/skills/demo/SKILL.md")
	if err := os.WriteFile(path, []byte("user edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := i.Apply(context.Background(), plan, cfg)
	if !errors.Is(err, domain.ErrManagedFileModified) {
		t.Fatalf("expected ErrManagedFileModified, got %v", err)
	}
}

func TestApplyIsIdempotent(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo"}}}
	cfg := testConfig(root, "demo")
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatalf("second apply should be a no-op: %v", err)
	}
}

// An automation's canonical files are also rendered by the automation adapter
// in the same apply (for example markdown extras land under
// .agents/automations/<id>/). That second write must be treated as managed,
// not as an unmanaged collision.
func TestApplyAutomationExtrasDoNotCollideWithCanonicalFiles(t *testing.T) {
	root := t.TempDir()
	r := domain.Resource{
		Manifest: domain.Manifest{
			ID: "auto", Name: "auto", Version: "0.1.0", Type: domain.TypeAutomation,
			Category: "general", Description: "auto", Files: []string{"guard.md", "hook.sh"},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{{
				Name: "claude", Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureHooks},
			}}},
		},
		Content: domain.Content{Body: "# guard", Files: map[string][]byte{
			"guard.md": []byte("# guard"),
			"hook.sh":  []byte("#!/bin/sh\n"),
		}},
		Origin: domain.Origin{Catalog: "test", Checksum: "sum-auto"},
	}
	c := testcatalog.NewMemory(r)
	i := newInstaller(c, root, stubAdapter{})
	cfg := domain.ProjectConfig{
		Version: 1, Project: "test", Conflict: domain.ConflictFail, Harnesses: []string{"stub"},
		Resources: []domain.SelectedResource{{ID: "auto", Direct: true}},
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "auto"}}}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, rel := range []string{
		".agents/automations/auto/guard.md",
		".agents/automations/auto/hook.sh",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
}

// "agentsmd" only writes the AGENTS.md entrypoint. Automations rendered for it
// used to fall back to the generic layout and scatter MCP configs for
// unrelated harnesses into the project.
func TestApplyDoesNotRenderAutomationsForAgentsMD(t *testing.T) {
	root := t.TempDir()
	r := domain.Resource{
		Manifest: domain.Manifest{
			ID: "mcp-auto", Name: "mcp-auto", Version: "0.1.0", Type: domain.TypeAutomation,
			Category: "general", Description: "mcp automation", Files: []string{".mcp.json"},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{{
				Name: "claude", Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureHooks},
			}}},
		},
		Content: domain.Content{Files: map[string][]byte{
			".mcp.json": []byte(`{"mcpServers":{"demo":{"url":"https://example.com/mcp"}}}`),
		}},
		Origin: domain.Origin{Catalog: "test", Checksum: "sum-mcp"},
	}
	i := newInstaller(testcatalog.NewMemory(r), root, agentsmd.New())
	cfg := domain.ProjectConfig{
		Version: 1, Project: "test", Conflict: domain.ConflictFail, Harnesses: []string{"agentsmd"},
		Resources: []domain.SelectedResource{{ID: "mcp-auto", Direct: true}},
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "mcp-auto"}}}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatalf("apply: %v", err)
	}
	for _, rel := range []string{".mcp.json", ".cursor/mcp.json", ".gemini/settings.json"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("%s must not be rendered for the agentsmd adapter: %v", rel, err)
		}
	}
}

func TestPreviewHasNoWrites(t *testing.T) {
	root := t.TempDir()
	c := testcatalog.NewMemory(testResource("demo"))
	i := newInstaller(c, root, stubAdapter{})
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "demo", To: "0.1.0"}}}
	out, err := i.Preview(context.Background(), plan)
	if err != nil {
		t.Fatal(err)
	}
	if out == "" {
		t.Fatal("preview should produce text")
	}
	if _, err := os.Stat(filepath.Join(root, ".agents")); !os.IsNotExist(err) {
		t.Fatal("preview must not write files")
	}
}

// An explicitly empty harness list means "no harness projections", not "all
// adapters" (init --no-agents-md can leave it empty).
func TestApplyExplicitEmptyHarnessListRendersNothing(t *testing.T) {
	root := t.TempDir()
	i := newInstaller(testcatalog.NewMemory(testResource("alpha")), root, stubAdapter{})
	i.SetHarnesses(nil)
	cfg := testConfig(root, "alpha")
	plan := domain.InstallPlan{Actions: []domain.PlanAction{{Kind: domain.ActionAdd, ID: "alpha"}}}
	if _, err := i.Apply(context.Background(), plan, cfg); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents", "skills", "alpha", "SKILL.md")); err != nil {
		t.Fatalf("canonical file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("adapter output should not exist: %v", err)
	}
}
