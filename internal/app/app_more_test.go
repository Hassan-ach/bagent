package app

import (
	"context"
	"errors"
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

func TestNewRegistryMore(t *testing.T) {
	reg, err := NewRegistry(stubAdapter{"zeta"}, stubAdapter{"alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := reg.Names(), []string{"alpha", "zeta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Names() = %v, want %v", got, want)
	}
	for _, name := range []string{"alpha", "zeta"} {
		a, err := reg.Get(name)
		if err != nil {
			t.Fatalf("Get(%q): %v", name, err)
		}
		if a.Name() != name {
			t.Fatalf("Get(%q).Name() = %q", name, a.Name())
		}
	}
}

func TestNewRegistryDuplicateMore(t *testing.T) {
	_, err := NewRegistry(stubAdapter{"dup"}, stubAdapter{"dup"})
	if err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("err = %v, want duplicate error", err)
	}
}

func TestNewRegistryNilMore(t *testing.T) {
	_, err := NewRegistry(stubAdapter{"ok"}, nil)
	if err == nil || !strings.Contains(err.Error(), "nil adapter") {
		t.Fatalf("err = %v, want nil adapter error", err)
	}
}

func TestRegistryGetNotFoundMore(t *testing.T) {
	reg, err := NewRegistry(stubAdapter{"alpha"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = reg.Get("missing")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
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
