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
	m := validManifest()
	m.ID = "a1-b2"
	if err := Manifest(m); err != nil {
		t.Fatalf("digits and interior hyphens must be accepted: %v", err)
	}
}

func TestManifestRejectsBadFields(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*domain.Manifest)
		want   string
	}{
		{"empty id", func(m *domain.Manifest) { m.ID = "" }, "id"},
		{"bad id pattern", func(m *domain.Manifest) { m.ID = "Bad_ID" }, "must match"},
		{"leading hyphen", func(m *domain.Manifest) { m.ID = "-abc" }, "must match"},
		{"dot", func(m *domain.Manifest) { m.ID = "a.b" }, "must match"},
		{"slash", func(m *domain.Manifest) { m.ID = "a/b" }, "must match"},
		{"space", func(m *domain.Manifest) { m.ID = "a b" }, "must match"},
		{"trailing newline", func(m *domain.Manifest) { m.ID = "abc\n" }, "must match"},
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

func TestCatalogRejectsDependencyCycle(t *testing.T) {
	mk := func(id string, deps ...string) domain.Resource {
		m := validManifest()
		m.ID = id
		for _, d := range deps {
			m.Dependencies = append(m.Dependencies, domain.Dependency{ID: d})
		}
		return domain.Resource{Manifest: m}
	}
	for name, tt := range map[string]struct {
		resources []domain.Resource
		want      string
	}{
		"two-cycle":                {[]domain.Resource{mk("a", "b"), mk("b", "a")}, "a: dependency cycle a -> b -> a"},
		"self-cycle":               {[]domain.Resource{mk("a", "a")}, "a: dependency cycle a -> a"},
		"long-cycle":               {[]domain.Resource{mk("a", "b"), mk("b", "c"), mk("c", "a")}, "a: dependency cycle a -> b -> c -> a"},
		"duplicate dep":            {[]domain.Resource{mk("a", "a", "a")}, "a: dependency cycle a -> a"},
		"shared root reports once": {[]domain.Resource{mk("x", "a"), mk("y", "a"), mk("a", "b"), mk("b", "a")}, "a: dependency cycle a -> b -> a"},
		"optional cycle":           {[]domain.Resource{mk("a", "b"), mk("b", "a")}, "dependency cycle"},
	} {
		t.Run(name, func(t *testing.T) {
			err := Catalog(tt.resources)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
			if got := strings.Count(err.Error(), "dependency cycle"); got != 1 {
				t.Fatalf("cycle reported %d times: %v", got, err)
			}
		})
	}
	// A cycle and an unrelated problem are both reported.
	missing := mk("a", "b")
	missing.Manifest.Dependencies = append(missing.Manifest.Dependencies, domain.Dependency{ID: "gone"})
	if err := Catalog([]domain.Resource{missing, mk("b", "a")}); err == nil ||
		!strings.Contains(err.Error(), "dependency cycle") || !strings.Contains(err.Error(), "missing dependency gone") {
		t.Fatalf("err = %v, want both a cycle and the missing dependency", err)
	}
	// A diamond is not a cycle.
	if err := Catalog([]domain.Resource{mk("a", "b", "c"), mk("b", "d"), mk("c", "d"), mk("d")}); err != nil {
		t.Fatalf("diamond rejected: %v", err)
	}
}
