package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
)

func loadHarnesses(t *testing.T, dir string) []string {
	t.Helper()
	cfg, err := manifest.LoadProject(filepath.Join(dir, ".agents", "config.yaml"))
	if err != nil {
		t.Fatalf("load project config: %v", err)
	}
	return cfg.Harnesses
}

func hasHarness(harnesses []string, want string) bool {
	for _, h := range harnesses {
		if h == want {
			return true
		}
	}
	return false
}

// Re-running init must not silently drop harnesses configured earlier: the
// resource selection merges, so the harness list should too.
func TestReinitMergesHarnesses(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "gamma", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("first init: %q, %v", out, err)
	}
	if out, err := runCLIAt(t, dir, "init", "--resource", "gamma", "--harness", "agentsmd", "--yes", "--no-detect"); err != nil {
		t.Fatalf("second init: %q, %v", out, err)
	}
	harnesses := loadHarnesses(t, dir)
	for _, want := range []string{"stub", "agentsmd"} {
		if !hasHarness(harnesses, want) {
			t.Fatalf("harness %s was dropped: %v", want, harnesses)
		}
	}
	body, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil || !strings.Contains(string(body), "<!-- managed by bagent -->") {
		t.Fatalf("agentsmd entrypoint missing: %q, %v", body, err)
	}
}

// A plain re-init (no --harness) keeps the configured list instead of
// injecting the defaults.
func TestReinitKeepsHarnessesWithoutFlag(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "gamma", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("first init: %q, %v", out, err)
	}
	if out, err := runCLIAt(t, dir, "init", "--resource", "gamma", "--yes", "--no-detect"); err != nil {
		t.Fatalf("second init: %q, %v", out, err)
	}
	harnesses := loadHarnesses(t, dir)
	if hasHarness(harnesses, "opencode") {
		t.Fatalf("plain re-init injected the default harness: %v", harnesses)
	}
	if !hasHarness(harnesses, "stub") {
		t.Fatalf("plain re-init dropped the configured harness: %v", harnesses)
	}
}

// Explicit flags still win over the merged list.
func TestReinitHarnessFlagOverrides(t *testing.T) {
	t.Run("--no-agents-md drops the entrypoint", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "agentsmd", "--yes", "--no-detect"); err != nil {
			t.Fatalf("first init: %q, %v", out, err)
		}
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--no-agents-md", "--yes", "--no-detect"); err != nil {
			t.Fatalf("second init: %q, %v", out, err)
		}
		if harnesses := loadHarnesses(t, dir); hasHarness(harnesses, "agentsmd") {
			t.Fatalf("--no-agents-md was defeated: %v", harnesses)
		}
	})
	t.Run("generic subsumes agentsmd", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "agentsmd", "--yes", "--no-detect"); err != nil {
			t.Fatalf("first init: %q, %v", out, err)
		}
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "generic", "--yes", "--no-detect"); err != nil {
			t.Fatalf("second init: %q, %v", out, err)
		}
		harnesses := loadHarnesses(t, dir)
		if !hasHarness(harnesses, "generic") || hasHarness(harnesses, "agentsmd") {
			t.Fatalf("generic and agentsmd both kept: %v", harnesses)
		}
		body, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(body), "# AGENTS.md") != 1 {
			t.Fatalf("AGENTS.md was rendered twice:\n%s", body)
		}
	})
}
