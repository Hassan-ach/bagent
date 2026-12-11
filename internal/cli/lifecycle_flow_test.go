package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

// initAndBump installs alpha, then bumps its catalog version to 0.2.0.
func initAndBump(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	manifestPath := filepath.Join(dir, "catalog", "general", "skills", "alpha", "manifest.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, []byte(strings.Replace(string(data), "version: 0.1.0", "version: 0.2.0", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestUpdateReportsAppliedUpgrades(t *testing.T) {
	dir := initAndBump(t)
	out, err := runCLIAt(t, dir, "update", "--yes")
	if err != nil {
		t.Fatalf("update: %q, %v", out, err)
	}
	if strings.Contains(out, "Updated 0 resource(s)") {
		t.Fatalf("an applied upgrade was reported as 0: %q", out)
	}
	if !strings.Contains(out, "Updated 1 resource(s)") {
		t.Fatalf("upgrade summary = %q, want Updated 1 resource(s)", out)
	}
	if out, err := runCLIAt(t, dir, "list"); err != nil || !strings.Contains(out, "0.2.0") {
		t.Fatalf("list after update: %q, %v", out, err)
	}
}

func TestUpdateUnknownIDFails(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "update", "nope", "--yes")
	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("update nope = %q, %v", out, err)
	}
}
