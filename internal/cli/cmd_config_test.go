package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/config"
	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestConfigShowMissing(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	out, err := runCLIWithConfig(t, dir, cfgPath, "config", "show")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "catalog: (not set; defaults to <dir>/catalog, then ") {
		t.Fatalf("out:\n%s", out)
	}
}

func TestConfigSetLocalCatalogAndShow(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	catDir := filepath.Join(dir, "mycatalog")
	if err := os.MkdirAll(catDir, 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", catDir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Saved catalog config") {
		t.Fatalf("out:\n%s", out)
	}
	out, err = runCLIWithConfig(t, dir, cfgPath, "config", "show")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "catalog.kind: local") || !strings.Contains(out, catDir) {
		t.Fatalf("out:\n%s", out)
	}
	cfg, err := config.LoadPath(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Catalog.Path != catDir || cfg.Catalog.Kind != config.KindLocal {
		t.Fatalf("cfg: %+v", cfg)
	}
}

func TestConfigSetGitHubCatalogReserved(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	out, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", "github:acme/catalog@main")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "not resolved yet") {
		t.Fatalf("out:\n%s", out)
	}
	cfg, err := config.LoadPath(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Catalog.Kind != config.KindGitHub || cfg.Catalog.Repo != "acme/catalog" || cfg.Catalog.Ref != "main" {
		t.Fatalf("cfg: %+v", cfg)
	}
}

func TestConfigCatalogUsedByDefault(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeCatalogResource(t, dir, "go", "skill-a", domain.TypeSkill)

	project := t.TempDir()
	if _, err := runCLIWithConfig(t, project, cfgPath, "config", "set-catalog", filepath.Join(dir, "catalog")); err != nil {
		t.Fatal(err)
	}

	if out, err := runCLIWithConfig(t, project, cfgPath, "init", "--resource", "skill-a", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	out, err := runCLIWithConfig(t, project, cfgPath, "list")
	if err != nil {
		t.Fatalf("list: %v\n%s", err, out)
	}
	if !strings.Contains(out, "skill-a") || !strings.Contains(out, "skill") {
		t.Fatalf("list should resolve type via configured catalog:\n%s", out)
	}
}

func TestCatalogFlagOverridesConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	if err := config.Save(cfgPath, config.Config{Version: 1, Catalog: config.CatalogSource{Kind: config.KindLocal, Path: filepath.Join(dir, "missing")}}); err != nil {
		t.Fatal(err)
	}
	writeCatalogResource(t, dir, "go", "skill-a", domain.TypeSkill)

	project := t.TempDir()
	out, err := runCLIWithConfig(t, project, cfgPath, "--catalog", filepath.Join(dir, "catalog"), "init", "--resource", "skill-a", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init with --catalog override: %v\n%s", err, out)
	}
}

func TestConfigSetAgentsOnly(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	out, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-agents-only", "true")
	if err != nil || !strings.Contains(out, "install.agents_only=true") {
		t.Fatalf("set: %q, %v", out, err)
	}
	cfg, err := config.LoadPath(cfgPath)
	if err != nil || !cfg.Install.AgentsOnly {
		t.Fatalf("cfg: %+v, %v", cfg, err)
	}
	out, err = runCLIWithConfig(t, dir, cfgPath, "config", "show")
	if err != nil || !strings.Contains(out, "install.agents_only: true") {
		t.Fatalf("show: %q, %v", out, err)
	}
	if _, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-agents-only", "maybe"); err == nil {
		t.Fatal("expected an error for an invalid boolean")
	}
}

func runCLIWithConfig(t *testing.T, dir, cfgPath string, args ...string) (string, error) {
	t.Helper()
	isolateDataDir(t, dir)

	_ = os.MkdirAll(filepath.Dir(cfgPath), 0o755)
	full := append([]string{"--dir", dir, "--config", cfgPath}, args...)
	var stdout, stderr stringsBuilder
	err := Run(full, &stdout, &stderr, stubAdapter{}, agentsmd.New())
	return stdout.String() + stderr.String(), err
}

type stringsBuilder struct{ b strings.Builder }

func (s *stringsBuilder) Write(p []byte) (int, error) { return s.b.Write(p) }
func (s *stringsBuilder) String() string              { return s.b.String() }

func TestConfigSetCatalogRejectsMissingPath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if _, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", filepath.Join(dir, "missing")); err == nil || !strings.Contains(err.Error(), "catalog path") {
		t.Fatalf("missing path err = %v", err)
	}
	if _, err := os.Stat(cfgPath); !os.IsNotExist(err) {
		t.Fatalf("config written despite rejection: %v", err)
	}
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", file); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("file path err = %v", err)
	}
}

func TestConfigSetCatalogStoresAbsolutePath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	catDir := filepath.Join(dir, "mycatalog")
	if err := os.MkdirAll(catDir, 0o755); err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, catDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", rel); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadPath(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(cfg.Catalog.Path) || cfg.Catalog.Path != catDir {
		t.Fatalf("stored path = %q, want absolute %q", cfg.Catalog.Path, catDir)
	}
}

func TestConfigSetCatalogKeepsHomeRelativePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, "catalog"), 0o755); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	if _, err := runCLIWithConfig(t, dir, cfgPath, "config", "set-catalog", "~/catalog"); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadPath(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Catalog.Path != "~/catalog" {
		t.Fatalf("stored path = %q, want ~/catalog", cfg.Catalog.Path)
	}
}

func TestDefaultCatalogDir(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	shared := filepath.Join(data, "bagent", "catalog")
	project := t.TempDir()

	got, err := resolveCatalog(project, "", config.Default(), false)
	if err != nil || got != shared {
		t.Fatalf("without a project catalog: got %q, %v, want %q", got, err, shared)
	}

	own := filepath.Join(project, "catalog")
	if err := os.Mkdir(own, 0o755); err != nil {
		t.Fatal(err)
	}
	got, err = resolveCatalog(project, "", config.Default(), false)
	if err != nil || got != own {
		t.Fatalf("with a project catalog: got %q, %v, want %q", got, err, own)
	}
}
