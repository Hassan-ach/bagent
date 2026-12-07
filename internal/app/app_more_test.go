package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

type stubAdapter struct{ name string }

func (s stubAdapter) Name() string { return s.name }

func (s stubAdapter) Capabilities() domain.Capabilities {
	return domain.Capabilities{Types: []domain.ResourceType{domain.TypeSkill}}
}

func (s stubAdapter) Render(context.Context, domain.Resource, domain.RenderConfig) ([]domain.OutputFile, error) {
	return nil, nil
}

func TestNewAppMore(t *testing.T) {
	root := t.TempDir()
	catalogDir := t.TempDir()
	a, err := New(root, catalogDir, stubAdapter{"opencode"})
	if err != nil {
		t.Fatal(err)
	}
	if a.Root != root || a.CatalogDir != catalogDir {
		t.Fatalf("paths = %q, %q", a.Root, a.CatalogDir)
	}
	if a.Catalog == nil || a.Registry == nil || a.Resolver == nil || a.Installer == nil || a.Lifecycle == nil {
		t.Fatalf("unwired component: %+v", a)
	}
	if !reflect.DeepEqual(a.Harnesses, []string{"opencode"}) {
		t.Fatalf("Harnesses = %v", a.Harnesses)
	}
	if _, err := a.Registry.Get("opencode"); err != nil {
		t.Fatal(err)
	}
}

func TestNewAppCatalogErrorMore(t *testing.T) {
	root := t.TempDir()
	catalogDir := t.TempDir()
	dir := filepath.Join(catalogDir, "broken", "skill", "bad")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("id: [broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(root, catalogDir, stubAdapter{"opencode"}); err == nil {
		t.Fatal("expected catalog error")
	}
}

func TestNewAppRegistryErrorMore(t *testing.T) {
	root := t.TempDir()
	catalogDir := t.TempDir()
	_, err := New(root, catalogDir, stubAdapter{"dup"}, stubAdapter{"dup"})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err = %v, want duplicate adapter error", err)
	}
}

func TestSetHarnessesMore(t *testing.T) {
	a, err := New(t.TempDir(), t.TempDir(), stubAdapter{"alpha"}, stubAdapter{"beta"})
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"alpha"}
	a.SetHarnesses(names)
	names[0] = "mutated"
	if !reflect.DeepEqual(a.Harnesses, []string{"alpha"}) {
		t.Fatalf("Harnesses = %v, want defensive copy", a.Harnesses)
	}
	a.SetHarnesses(nil)
	if len(a.Harnesses) != 0 {
		t.Fatalf("Harnesses = %v, want empty", a.Harnesses)
	}
}
