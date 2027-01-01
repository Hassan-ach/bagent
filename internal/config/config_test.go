package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingReturnsDefault(t *testing.T) {
	cfg, err := LoadPath(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Version != Version || cfg.Catalog.Path != "" {
		t.Fatalf("unexpected default: %+v", cfg)
	}
}

func TestSaveLoadLocalCatalog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	want := Config{Version: 1, Catalog: CatalogSource{Kind: KindLocal, Path: "/tmp/catalog"}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Catalog.Kind != KindLocal || got.Catalog.Path != "/tmp/catalog" {
		t.Fatalf("got %+v", got)
	}
}

func TestSaveLoadInstallConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, Config{Version: 1, Install: InstallConfig{AgentsOnly: true}}); err != nil {
		t.Fatal(err)
	}
	got, err := LoadPath(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Install.AgentsOnly {
		t.Fatalf("agents_only not loaded: %+v", got)
	}
}

func TestResolveCatalogPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := Config{Version: 1, Catalog: CatalogSource{Kind: KindLocal, Path: "~/catalog"}}
	p, ok, err := cfg.ResolveCatalogPath()
	if err != nil || !ok || p != filepath.Join(home, "catalog") {
		t.Fatalf("p=%q ok=%v err=%v", p, ok, err)
	}

	t.Setenv(envCatalog, "~/override")
	p, ok, err = cfg.ResolveCatalogPath()
	if err != nil || !ok || p != filepath.Join(home, "override") {
		t.Fatalf("env override: p=%q ok=%v err=%v", p, ok, err)
	}
}

func TestResolveCatalogPathUnsupportedKind(t *testing.T) {
	cfg := Config{Version: 1, Catalog: CatalogSource{Kind: KindGitHub, Repo: "acme/catalog"}}
	_, _, err := cfg.ResolveCatalogPath()
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidate(t *testing.T) {
	if err := (Config{Version: 1, Catalog: CatalogSource{Kind: KindLocal}}).Validate(); err == nil {
		t.Fatal("expected local path error")
	}
	if err := (Config{Version: 1, Catalog: CatalogSource{Kind: KindGitHub}}).Validate(); err == nil {
		t.Fatal("expected github repo/url error")
	}
	if err := (Config{Version: 1, Catalog: CatalogSource{Kind: Kind("weird"), Path: "x"}}).Validate(); err == nil {
		t.Fatal("expected unsupported kind error")
	}
}

func TestPathEnvOverride(t *testing.T) {
	t.Setenv(envConfig, "/tmp/bagent-config.yaml")
	if got := Path(); got != "/tmp/bagent-config.yaml" {
		t.Fatalf("got %q", got)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("version: ["), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadPath(path); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestDataDir(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	if got := DataDir(); got != filepath.Join(data, "bagent") {
		t.Errorf("DataDir() = %s, want it under XDG_DATA_HOME", got)
	}
	if got := DefaultCatalogDir(); got != filepath.Join(data, "bagent", "catalog") {
		t.Errorf("DefaultCatalogDir() = %s", got)
	}
	// The XDG rules say a relative path must be ignored.
	t.Setenv("XDG_DATA_HOME", "relative")
	if got := DataDir(); !filepath.IsAbs(got) {
		t.Errorf("DataDir() = %s, want an absolute path", got)
	}
}
