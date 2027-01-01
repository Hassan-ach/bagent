package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/adapters/claude"
	"github.com/Hassan-ach/bagent/internal/domain"
)

type stubAdapter struct{}

func (stubAdapter) Name() string { return "stub" }
func (s stubAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill, domain.TypeAgent, domain.TypeCommand, domain.TypeRule, domain.TypeWorkflow}}
}
func (s stubAdapter) Render(_ context.Context, r domain.Resource, _ domain.RenderConfig) ([]domain.OutputFile, error) {
	return []domain.OutputFile{{
		Path: "AGENTS.md", Data: []byte("# " + r.Manifest.ID + "\n"), Mode: 0o644, Managed: true,
	}}, nil
}

func writeCatResource(t *testing.T, root, id string, typ domain.ResourceType) {
	t.Helper()
	bodyName := "SKILL.md"
	if typ != domain.TypeSkill {
		bodyName = id + ".md"
	}
	dir := filepath.Join(root, "catalog", "general", typ.Plural(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := "id: " + id + "\nname: " + id + "\nversion: 0.1.0\ntype: " + string(typ) +
		"\ncategory: general\ndescription: test " + id + "\ntags: [go]\nfiles:\n  - " + bodyName +
		"\ncompatibility:\n  harnesses:\n    - name: stub\n      strategy: native\n"
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, bodyName), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "bagent-cli-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("BAGENT_CONFIG", filepath.Join(dir, "config.yaml"))
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// isolateDataDir keeps the default catalog of a test out of the real home folder.
func isolateDataDir(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, ".data"))
}

func runCLI(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	isolateDataDir(t, dir)
	t.Setenv("BAGENT_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	var stdout, stderr bytes.Buffer
	full := append([]string{"--dir", dir}, args...)
	err := Run(full, &stdout, &stderr, stubAdapter{}, agentsmd.New(), claude.New())
	return stdout.String() + stderr.String(), err
}

func TestBrowseSearchValidate(t *testing.T) {
	dir := t.TempDir()
	writeCatResource(t, dir, "golang-patterns", domain.TypeSkill)
	out, err := runCLI(t, dir, "browse")
	if err != nil || !strings.Contains(out, "golang-patterns") {
		t.Fatalf("browse: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "search", "golang")
	if err != nil || !strings.Contains(out, "golang-patterns") {
		t.Fatalf("search: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "validate")
	if err != nil || !strings.Contains(out, "OK") {
		t.Fatalf("validate: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "browse", "--category", "nosuch")
	if err != nil || !strings.Contains(out, "No resources match") {
		t.Fatalf("browse filtered empty: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "browse", "--search=zzzznomatch")
	if err != nil || !strings.Contains(out, "No resources match") {
		t.Fatalf("browse search empty: %q, %v", out, err)
	}
	if out, err := runCLI(t, t.TempDir(), "list"); err != nil || !strings.Contains(out, "No resources installed") {
		t.Fatalf("list empty project: %q, %v", out, err)
	}
}

func TestInitAddListRemoveDoctorLifecycle(t *testing.T) {
	dir := t.TempDir()
	writeCatResource(t, dir, "alpha", domain.TypeSkill)
	writeCatResource(t, dir, "beta", domain.TypeSkill)
	out, err := runCLI(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	for _, rel := range []string{".agents/config.yaml", ".agents/manifest.json", ".agents/bagent.lock.json", ".agents/skills/alpha/SKILL.md", "AGENTS.md"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	out, err = runCLI(t, dir, "list")
	if err != nil || !strings.Contains(out, "alpha") {
		t.Fatalf("list: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "add", "beta", "--yes")
	if err != nil {
		t.Fatalf("add: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "doctor")
	if err != nil || !strings.Contains(out, "OK") {
		t.Fatalf("doctor: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "remove", "beta", "--yes")
	if err != nil {
		t.Fatalf("remove: %q, %v", out, err)
	}
	cfgData, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil || strings.Contains(string(cfgData), "beta") {
		t.Fatalf("config after remove: %q, %v", cfgData, err)
	}
	out, err = runCLI(t, dir, "update")
	if err != nil || !strings.Contains(out, "alpha") {
		t.Fatalf("update: %q, %v", out, err)
	}
	out, err = runCLI(t, dir, "sync")
	if err != nil || !strings.Contains(out, "alpha") {
		t.Fatalf("sync: %q, %v", out, err)
	}
}

func TestInitPreviewDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	writeCatResource(t, dir, "alpha", domain.TypeSkill)
	out, err := runCLI(t, dir, "init", "--resource", "alpha", "--yes=false", "--no-detect")
	if err != nil {
		t.Fatalf("init preview: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
		t.Fatal("preview should not write .agents")
	}
}
