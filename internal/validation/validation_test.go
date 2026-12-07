package validation

import (
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func validManifest() domain.Manifest {
	return domain.Manifest{
		ID: "golang-patterns", Name: "Go Patterns", Version: "0.1.0",
		Type: domain.TypeSkill, Category: "languages/go", Description: "Idiomatic Go",
		Files: []string{"SKILL.md"},
		Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{
			{Name: "opencode", Strategy: domain.StrategyNative},
		}},
	}
}

func TestManifestValid(t *testing.T) {
	if err := Manifest(validManifest()); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
}

func TestManifestRejectsBadFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domain.Manifest)
		want   string
	}{
		{"empty id", func(m *domain.Manifest) { m.ID = "" }, "id"},
		{"bad version", func(m *domain.Manifest) { m.Version = "1.2" }, "version"},
		{"bad type", func(m *domain.Manifest) { m.Type = "widget" }, "type"},
		{"empty category", func(m *domain.Manifest) { m.Category = "" }, "category"},
		{"empty description", func(m *domain.Manifest) { m.Description = "" }, "description"},
		{"empty files", func(m *domain.Manifest) { m.Files = nil }, "files"},
		{"bad strategy", func(m *domain.Manifest) { m.Compatibility.Harnesses[0].Strategy = "magic" }, "strategy"},
		{"duplicate files", func(m *domain.Manifest) { m.Files = []string{"SKILL.md", "SKILL.md"} }, "duplicate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := validManifest()
			tt.mutate(&m)
			err := Manifest(m)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error %q does not mention %q", err, tt.want)
			}
		})
	}
}

func TestCatalogChecks(t *testing.T) {
	good := []domain.Resource{{Manifest: validManifest()}}
	if err := Catalog(good); err != nil {
		t.Fatalf("valid catalog rejected: %v", err)
	}
	dup := []domain.Resource{{Manifest: validManifest()}, {Manifest: validManifest()}}
	if err := Catalog(dup); err == nil {
		t.Fatal("expected duplicate id error")
	}
	badDep := validManifest()
	badDep.Dependencies = []domain.Dependency{{ID: "missing"}}
	if err := Catalog([]domain.Resource{{Manifest: badDep}}); err == nil {
		t.Fatal("expected missing dependency error")
	}
}
