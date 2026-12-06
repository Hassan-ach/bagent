package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/adapters/agentsmd"
	"github.com/bagi/bagent/internal/domain"
)

func runCLIWith(t *testing.T, dir string, adapters []domain.Adapter, args ...string) (string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	full := append([]string{"--dir", dir, "--catalog", filepath.Join(dir, "catalog")}, args...)
	err := Run(full, &stdout, &stderr, adapters...)
	return stdout.String() + stderr.String(), err
}

func writeSetupFiles(t *testing.T, dir string) {
	t.Helper()
	facets := `languages:
  go: [alpha]
  rust: [beta]
strategies:
  tdd: [gamma]
`
	baseline := `resources: [delta]
`
	if err := os.MkdirAll(filepath.Join(dir, "catalog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog", "facets.yaml"), []byte(facets), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog", "baseline.yaml"), []byte(baseline), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"alpha", "beta", "gamma", "delta"} {
		writeCatalogResource(t, dir, "general", id, domain.TypeSkill)
	}
}

func TestInitWithLanguageAndStrategy(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	out, err := runCLIAt(t, dir, "init", "--language", "go", "--strategy", "tdd", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	for _, want := range []string{"Languages: go", "Strategies: tdd", "Baseline: 1 resource(s) included"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"languages:", "- go", "strategies:", "- tdd", "id: alpha", "id: delta", "id: gamma"} {
		if !strings.Contains(string(cfg), want) {
			t.Errorf("config missing %q:\n%s", want, cfg)
		}
	}
}

func TestInitNoBaseline(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	out, err := runCLIAt(t, dir, "init", "--language", "rust", "--no-baseline", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "delta") {
		t.Errorf("baseline should be excluded:\n%s", cfg)
	}
	if !strings.Contains(string(cfg), "beta") {
		t.Errorf("rust resource missing:\n%s", cfg)
	}
}

func TestInitInteractivePrompt(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	var stdout, stderr strings.Builder
	err := RunWithInput(strings.NewReader("1\n1\ny\n"),
		[]string{"--dir", dir, "init", "--interactive", "--harness", "stub", "--yes", "--no-detect"},
		&stdout, &stderr, stubAdapter{})
	if err != nil {
		t.Fatalf("interactive init: %v\n%s%s", err, stdout.String(), stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{"Languages you are working with", "Strategies you follow", "Include the general baseline"} {
		if !strings.Contains(out, want) {
			t.Errorf("prompt missing %q:\n%s", want, out)
		}
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- go", "- tdd", "alpha", "gamma", "delta"} {
		if !strings.Contains(string(cfg), want) {
			t.Errorf("config missing %q:\n%s", want, cfg)
		}
	}
}

func TestInitUnknownFacet(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	_, err := runCLIAt(t, dir, "init", "--language", "cobol", "--yes", "--no-detect")
	if err == nil || !strings.Contains(err.Error(), "language:cobol") {
		t.Fatalf("expected unknown facet error, got %v", err)
	}
}

func TestAgentsMdIsRoutingEntrypoint(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	out, err := runCLIWith(t, dir, []domain.Adapter{stubAdapter{}, agentsmd.New()}, "init", "--resource", "alpha", "--harness", "agentsmd", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	for _, want := range []string{"# AGENTS.md", "## Routing", "| general | `.agents/skills/alpha/SKILL.md` |", "## Loading policy"} {
		if !strings.Contains(body, want) {
			t.Errorf("AGENTS.md missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "# alpha\n") {
		t.Errorf("AGENTS.md should route, not inline the resource body:\n%s", body)
	}
}
