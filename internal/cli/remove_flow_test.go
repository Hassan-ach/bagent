package cli

import (
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRemoveDependentAndDependencyTogether(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill, "beta")
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "remove", "alpha", "beta", "--yes")
	if err != nil {
		t.Fatalf("remove both: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || strings.Contains(out, "alpha") || strings.Contains(out, "beta") {
		t.Fatalf("list after removing both: %q, %v", out, err)
	}
}

func TestRemoveReportsUninstalledHonestly(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "remove", "missing", "--yes")
	if err != nil {
		t.Fatalf("remove uninstalled: %q, %v", out, err)
	}
	if strings.Contains(out, "Removed 1") {
		t.Fatalf("claimed a removal that did not happen: %q", out)
	}
	if !strings.Contains(out, "not installed") {
		t.Fatalf("missing warning: %q", out)
	}
	if !strings.Contains(out, "Nothing to remove.") {
		t.Fatalf("missing empty plan message: %q", out)
	}
	// Duplicate ids are one removal.
	out, err = runCLIAt(t, dir, "remove", "alpha", "alpha", "--yes")
	if err != nil || !strings.Contains(out, "Removed 1 resource(s)") {
		t.Fatalf("remove duplicate id: %q, %v", out, err)
	}
}

func TestRemoveMixedBatch(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	// One installed id and one typo: remove alpha, warn once, count one.
	out, err := runCLIAt(t, dir, "remove", "alpha", "missing", "--yes")
	if err != nil {
		t.Fatalf("remove mixed: %q, %v", out, err)
	}
	if !strings.Contains(out, "Warning: resource missing is not installed") {
		t.Fatalf("missing warning: %q", out)
	}
	if !strings.Contains(out, "Removed 1 resource(s)") {
		t.Fatalf("wrong count: %q", out)
	}
	if out, _ := runCLIAt(t, dir, "list"); !strings.Contains(out, "No resources installed.") {
		t.Fatalf("resource was not removed: %q", out)
	}
}

func TestRemoveAllResources(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "beta", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "remove", "alpha", "beta", "--yes")
	if err != nil || !strings.Contains(out, "0 remain") {
		t.Fatalf("remove all: %q, %v", out, err)
	}
	if out, _ := runCLIAt(t, dir, "list"); !strings.Contains(out, "No resources installed.") {
		t.Fatalf("list after remove all: %q", out)
	}
}

func TestRemoveBlockedByDependentOutsideBatch(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill, "beta")
	writeCatalogResource(t, dir, "general", "gamma", domain.TypeSkill, "alpha")
	if out, err := runCLIAt(t, dir, "init", "--resource", "gamma", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "remove", "beta", "alpha", "--yes")
	if err == nil || !strings.Contains(err.Error(), "required by gamma") {
		t.Fatalf("remove should be blocked by gamma: %q, %v", out, err)
	}
}
