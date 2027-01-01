package e2e

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/manifest"
)

var (
	binDir    string
	bagentBin string
	bgtBin    string
	catalog   string
)

func TestMain(m *testing.M) {
	root, err := filepath.Abs("../../")
	if err != nil {
		panic(err)
	}
	catalog = filepath.Join(root, "catalog")
	binDir, err = os.MkdirTemp("", "bagent-e2e-")
	if err != nil {
		panic(err)
	}
	bagentBin = filepath.Join(binDir, "bagent")
	bgtBin = filepath.Join(binDir, "bgt")
	for target, pkg := range map[string]string{bagentBin: "./cmd/bagent", bgtBin: "./cmd/bgt"} {
		cmd := exec.Command("go", "build", "-o", target, pkg)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			panic(string(out) + err.Error())
		}
	}
	code := m.Run()
	_ = os.RemoveAll(binDir)
	os.Exit(code)
}

func run(t *testing.T, binary, project string, args ...string) (string, error) {
	t.Helper()
	full := append([]string{"--dir", project, "--catalog", catalog}, args...)
	cmd := exec.Command(binary, full...)

	cmd.Env = append(os.Environ(), "BAGENT_CONFIG="+filepath.Join(t.TempDir(), "config.yaml"),
		"XDG_DATA_HOME="+t.TempDir())
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func TestValidateSeededCatalog(t *testing.T) {
	project := t.TempDir()
	out, err := run(t, bagentBin, project, "validate")
	if err != nil || !strings.Contains(out, "OK:") || !strings.Contains(out, "resource(s) validated") {
		t.Fatalf("validate: %q, %v", out, err)
	}
}

func TestInitWithTwoAdaptersAndLifecycle(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example.com/demo\n\ngo 1.23\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := run(t, bagentBin, project, "init",
		"--resource", "golang-patterns", "--resource", "tdd-workflow",
		"--harness", "opencode", "--harness", "agentsmd", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	for _, rel := range []string{
		".agents/config.yaml", ".agents/manifest.json", ".agents/bagent.lock.json",
		".agents/skills/golang-patterns/SKILL.md", ".agents/skills/tdd-workflow/SKILL.md",
		".opencode/skills/golang-patterns/SKILL.md", "AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	out, err = run(t, bagentBin, project, "list")
	if err != nil || !strings.Contains(out, "golang-patterns") || !strings.Contains(out, "tdd-workflow") {
		t.Fatalf("list: %q, %v", out, err)
	}
	out, err = run(t, bagentBin, project, "doctor")
	if err != nil || !strings.Contains(out, "OK") {
		t.Fatalf("doctor: %q, %v", out, err)
	}
	exportDir := filepath.Join(t.TempDir(), "export")
	out, err = run(t, bagentBin, project, "export", exportDir)
	if err != nil || !strings.Contains(out, "bagent.lock.json") {
		t.Fatalf("export: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(exportDir, "config.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestRemoveBlockedByDependent(t *testing.T) {
	project := t.TempDir()
	out, err := run(t, bagentBin, project, "init", "--resource", "golang-patterns", "--resource", "tdd-workflow",
		"--harness", "agentsmd", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	cfgPath := filepath.Join(project, ".agents", "config.yaml")
	cfg, err := manifest.LoadProject(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	for i := range cfg.Resources {
		if cfg.Resources[i].ID == "golang-patterns" {
			cfg.Resources[i].Dependencies = []string{"tdd-workflow"}
		}
	}
	if err := manifest.SaveProject(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	out, err = run(t, bagentBin, project, "remove", "tdd-workflow", "--yes")
	if err == nil || !strings.Contains(out, "required by") {
		t.Fatalf("expected dependent guard: %q, %v", out, err)
	}
}

func TestSkillInstallGlobal(t *testing.T) {
	project := t.TempDir()
	dest := t.TempDir()
	out, err := run(t, bagentBin, project, "skill", "install", "bagent-cli", "--dest", dest)
	if err != nil {
		t.Fatalf("skill install bagent-cli: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "bagent-cli", "SKILL.md")); err != nil {
		t.Errorf("missing bagent-cli/SKILL.md: %v", err)
	}
	out, err = run(t, bagentBin, project, "skill", "install", "stacked-delivery", "--dest", dest)
	if err != nil {
		t.Fatalf("skill install stacked-delivery: %q, %v", out, err)
	}
	for _, rel := range []string{
		"stacked-delivery/SKILL.md",
		"stacked-delivery/references/delivery-rules.md",
		"stacked-delivery/assets/subagent-brief.md",
	} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
}

func TestAliasSharesVersion(t *testing.T) {
	a, err := run(t, bagentBin, t.TempDir(), "--version")
	if err != nil {
		t.Fatal(err)
	}
	b, err := run(t, bgtBin, t.TempDir(), "--version")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(a) != strings.TrimSpace(b) {
		t.Fatalf("alias mismatch: %q vs %q", a, b)
	}
	if !strings.Contains(a, "bagent") {
		t.Fatalf("version output = %q", a)
	}
}
