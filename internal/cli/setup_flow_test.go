package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/domain"
)

func runCLIWith(t *testing.T, dir string, adapters []domain.Adapter, args ...string) (string, error) {
	t.Helper()
	t.Setenv("BAGENT_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	var stdout, stderr bytes.Buffer
	// Only pass --catalog explicitly when it exists; otherwise the command
	// exercises the implicit <dir>/catalog default, like a real invocation.
	full := []string{"--dir", dir}
	if _, err := os.Stat(filepath.Join(dir, "catalog")); err == nil {
		full = append(full, "--catalog", filepath.Join(dir, "catalog"))
	}
	full = append(full, args...)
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

func TestInitInteractiveBaselineUncheck(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	var stdout, stderr strings.Builder
	// languages: 1 (go), strategies: 1 (tdd), baseline: y, review: y,
	// search "delta", toggle item 1, finish.
	input := strings.NewReader("1\n1\ny\ny\ndelta\n1\n\n")
	err := RunWithInput(input,
		[]string{"--dir", dir, "init", "--interactive", "--harness", "stub", "--yes", "--no-detect"},
		&stdout, &stderr, stubAdapter{})
	if err != nil {
		t.Fatalf("interactive init: %v\n%s%s", err, stdout.String(), stderr.String())
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "delta") {
		t.Errorf("unchecked baseline resource still installed:\n%s", cfg)
	}
	for _, want := range []string{"alpha", "gamma"} {
		if !strings.Contains(string(cfg), want) {
			t.Errorf("missing %q:\n%s", want, cfg)
		}
	}
}

func TestInitExcludeFlag(t *testing.T) {
	dir := t.TempDir()
	writeSetupFiles(t, dir)
	out, err := runCLIAt(t, dir, "init", "--language", "go", "--exclude", "alpha", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	if !strings.Contains(out, "Excluded: alpha") {
		t.Errorf("output missing exclude note:\n%s", out)
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg), "alpha") {
		t.Errorf("excluded resource installed:\n%s", cfg)
	}
	if !strings.Contains(string(cfg), "delta") {
		t.Errorf("baseline should remain:\n%s", cfg)
	}
}

func TestSearchFiltersOnSubcommands(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "languages/go", "beta", domain.TypeSkill)
	writeCatalogResource(t, dir, "testing", "gamma", domain.TypeAgent)

	out, err := runCLIAt(t, dir, "browse", "--search=beta")
	if err != nil {
		t.Fatalf("browse: %q, %v", out, err)
	}
	if !strings.Contains(out, "beta") || strings.Contains(out, "alpha") || strings.Contains(out, "gamma") {
		t.Errorf("browse search = %q", out)
	}

	out, err = runCLIAt(t, dir, "browse", "--search=language")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Errorf("browse search by category = %q, %v", out, err)
	}

	// `--search value` (space form) must filter too, not be ignored.
	out, err = runCLIAt(t, dir, "browse", "--search", "beta")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") || strings.Contains(out, "gamma") {
		t.Errorf("browse search space form = %q, %v", out, err)
	}

	// A bare positional query filters as well.
	out, err = runCLIAt(t, dir, "browse", "beta")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Errorf("browse positional = %q, %v", out, err)
	}
	// Mixing both forms with different values is ambiguous.
	if _, err := runCLIAt(t, dir, "browse", "--search=beta", "alpha"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("ambiguous browse search: %v", err)
	}
	// An empty or case-equivalent positional is not ambiguous.
	if out, err := runCLIAt(t, dir, "browse", "--search=beta", ""); err != nil || !strings.Contains(out, "beta") {
		t.Errorf("empty positional = %q, %v", out, err)
	}
	if out, err := runCLIAt(t, dir, "browse", "--search=beta", "BETA"); err != nil || !strings.Contains(out, "beta") {
		t.Errorf("case-equivalent positional = %q, %v", out, err)
	}
	// A bare --search stays valid (sentinel) and must not error.
	out, err = runCLIAt(t, dir, "browse", "--search", "--no-tui")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") || !strings.Contains(out, "gamma") {
		t.Errorf("browse bare --search = %q, %v", out, err)
	}
	// A multi-token query without quotes gets a clear error.
	if _, err := runCLIAt(t, dir, "browse", "--search", "a", "b"); err == nil || !strings.Contains(err.Error(), "quoted") {
		t.Errorf("multi-word search: %v", err)
	}

	if _, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "gamma", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, dir, "list", "--search=gamma")
	if err != nil || !strings.Contains(out, "gamma") || strings.Contains(out, "alpha") {
		t.Errorf("list search = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--search", "gamma")
	if err != nil || !strings.Contains(out, "gamma") || strings.Contains(out, "alpha") {
		t.Errorf("list search space form = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--search=zzzznomatch")
	if err != nil || !strings.Contains(out, "No resources match") {
		t.Errorf("list filtered empty = %q, %v", out, err)
	}
	// --search cannot be combined with explicit IDs on add/remove.
	if _, err := runCLIAt(t, dir, "add", "--search", "alpha", "--yes"); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("add search+id: %v", err)
	}
	if _, err := runCLIAt(t, dir, "remove", "--search", "gamma", "--yes"); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("remove search+id: %v", err)
	}

	profiles := filepath.Join(dir, "catalog", "profiles")
	if err := os.MkdirAll(profiles, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		"id: go-backend\nname: Go\nresources: [alpha]\n",
		"id: rust-backend\nname: Rust\nresources: [beta]\n",
	} {
		id := strings.SplitN(p, "\n", 2)[0]
		if err := os.WriteFile(filepath.Join(profiles, strings.TrimPrefix(id, "id: ")+".yaml"), []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err = runCLIAt(t, dir, "profile", "list", "--no-tui", "--search", "rust")
	if err != nil || !strings.Contains(out, "rust-backend") || strings.Contains(out, "go-backend") {
		t.Errorf("profile list search = %q, %v", out, err)
	}
	// A bare --search is a valid empty seed, not a parse error.
	out, err = runCLIAt(t, dir, "profile", "list", "--no-tui", "--search")
	if err != nil || !strings.Contains(out, "rust-backend") {
		t.Errorf("profile list bare search = %q, %v", out, err)
	}
	// `--search=value` and a plain positional filter the same way.
	for _, args := range [][]string{
		{"profile", "list", "--no-tui", "--search=rust"},
		{"profile", "list", "--no-tui", "rust"},
	} {
		out, err = runCLIAt(t, dir, args...)
		if err != nil || !strings.Contains(out, "rust-backend") || strings.Contains(out, "go-backend") {
			t.Errorf("%v = %q, %v", args, out, err)
		}
	}
	// Conflicting flag value and positional are ambiguous.
	if _, err := runCLIAt(t, dir, "profile", "list", "--no-tui", "--search=rust", "go"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("profile list ambiguous: %v", err)
	}
}

type fileAdapter struct{}

func (fileAdapter) Name() string { return "file" }

func (fileAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}

func (fileAdapter) Render(_ context.Context, r domain.Resource, _ domain.RenderConfig) ([]domain.OutputFile, error) {
	return []domain.OutputFile{{Path: "notes/out.md", Data: []byte(r.Manifest.ID), Mode: 0o644, Managed: true}}, nil
}

func TestInitAlwaysAddsAgentsMdEntrypoint(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if _, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "AGENTS.md")); err != nil {
		t.Fatalf("AGENTS.md should be generated by default: %v", err)
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cfg), "- agentsmd") {
		t.Fatalf("config should record the agentsmd entrypoint:\n%s", cfg)
	}

	other := t.TempDir()
	writeCatalogResource(t, other, "general", "alpha", domain.TypeSkill)
	if _, err := runCLIWith(t, other, []domain.Adapter{fileAdapter{}, agentsmd.New()},
		"init", "--resource", "alpha", "--harness", "file", "--no-agents-md", "--yes", "--no-detect"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(other, "AGENTS.md")); !os.IsNotExist(err) {
		t.Fatalf("AGENTS.md should be skipped with --no-agents-md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(other, "notes", "out.md")); err != nil {
		t.Fatalf("harness output missing: %v", err)
	}
}

func TestInitGenericDoesNotDuplicateAgentsMd(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if _, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "generic", "--yes", "--no-detect"); err != nil {
		t.Fatal(err)
	}
	cfg, err := os.ReadFile(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(cfg), "agentsmd") != 0 {
		t.Fatalf("generic already covers AGENTS.md:\n%s", cfg)
	}
	data, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "<!-- managed by bagent -->") != 1 {
		t.Fatalf("AGENTS.md should be rendered exactly once:\n%s", data)
	}
}

func TestInitRejectsUnknownHarness(t *testing.T) {
	cases := [][]string{
		{"--harness", "nope"},
		{"--harness", "nope", "--no-agents-md"},
		{"--harness", "stub", "--harness", "nope"},
	}
	for _, flags := range cases {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			dir := t.TempDir()
			writeCatResource(t, dir, "alpha", domain.TypeSkill)
			args := append([]string{"init", "--resource", "alpha", "--yes", "--no-detect"}, flags...)
			_, err := runCLIAt(t, dir, args...)
			if err == nil || !strings.Contains(err.Error(), "unknown harness") || !strings.Contains(err.Error(), "nope") {
				t.Fatalf("err = %v", err)
			}
			if _, statErr := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(statErr) {
				t.Fatalf("invalid harness must not write project state: %v", statErr)
			}
		})
	}
}
