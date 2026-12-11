package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestExportUninitializedProjectFails(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out")
	out, err := runCLIAt(t, dir, "export", dest)
	if err == nil || !strings.Contains(err.Error(), "not a bagent workspace") {
		t.Fatalf("export = %q, %v", out, err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatalf("export created the destination for nothing: %v", statErr)
	}
}

func TestDoctorUninitializedProjectFailsFriendly(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "doctor")
	if err == nil || !strings.Contains(err.Error(), "not a bagent workspace") {
		t.Fatalf("doctor = %q, %v", out, err)
	}
	if strings.Contains(err.Error(), "read project config") {
		t.Fatalf("raw file error leaked: %v", err)
	}
}

func TestAddSearchWithoutTerminalExplains(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "add", "--search=alpha", "--yes")
	if err == nil || !strings.Contains(err.Error(), "needs a terminal") {
		t.Fatalf("add --search = %q, %v", out, err)
	}
}

func TestRemoveSearchWithoutTerminalExplains(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "remove", "--search=alpha", "--yes")
	if err == nil || !strings.Contains(err.Error(), "needs a terminal") {
		t.Fatalf("remove --search = %q, %v", out, err)
	}
}

func TestFetchInvalidURLExplains(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "fetch", "not-a-url", "--yes")
	if err == nil || !strings.Contains(err.Error(), "invalid url") {
		t.Fatalf("fetch not-a-url = %q, %v", out, err)
	}
}

func TestImportCatalogPathIsAFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "skill.md")
	if err := os.WriteFile(src, []byte("---\nname: imported-skill\n---\n# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fileCatalog := filepath.Join(dir, "catalog-file")
	if err := os.WriteFile(fileCatalog, []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLIAt(t, dir, "import", src, "--catalog", fileCatalog)
	if err == nil || !strings.Contains(err.Error(), "is not a directory") {
		t.Fatalf("import --catalog file = %q, %v", out, err)
	}
}

func TestImportReportsReplacement(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "skill.md")
	if err := os.WriteFile(src, []byte("---\nname: imported-skill\n---\n# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLIAt(t, dir, "import", src); err != nil || !strings.Contains(out, "imported imported-skill") {
		t.Fatalf("first import: %q, %v", out, err)
	}
	out, err := runCLIAt(t, dir, "import", src)
	if err != nil || !strings.Contains(out, "replaced imported-skill") {
		t.Fatalf("second import = %q, %v", out, err)
	}
}

func TestInitWarnsOnUnsupportedHarness(t *testing.T) {
	dir := t.TempDir()
	resDir := writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	manifestPath := filepath.Join(resDir, "manifest.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, []byte(strings.Replace(string(data), "strategy: native", "strategy: unsupported", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	if !strings.Contains(out, "declares harness stub as unsupported") {
		t.Fatalf("no unsupported-harness warning: %q", out)
	}
}
