package catalog

import (
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/domain"
)

func writeMoreResource(t *testing.T, root, id, category string, typ domain.ResourceType, tags ...string) {
	t.Helper()
	bodyName := "SKILL.md"
	if typ != domain.TypeSkill {
		bodyName = id + ".md"
	}
	dir := filepath.Join(root, filepath.FromSlash(category), typ.Plural(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	b.WriteString("id: " + id + "\n")
	b.WriteString("name: " + id + "\n")
	b.WriteString("version: 0.1.0\n")
	b.WriteString("type: " + string(typ) + "\n")
	b.WriteString("category: " + category + "\n")
	b.WriteString("description: resource " + id + "\n")
	if len(tags) > 0 {
		b.WriteString("tags:\n")
		for _, tag := range tags {
			b.WriteString("  - " + tag + "\n")
		}
	}
	b.WriteString("files:\n  - " + bodyName + "\n")
	b.WriteString("compatibility:\n  harnesses:\n    - name: opencode\n      strategy: native\n")
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, bodyName), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFSCatalogSearchAndListFiltersMore(t *testing.T) {
	root := t.TempDir()
	writeMoreResource(t, root, "alpha-skill", "cat/one", domain.TypeSkill, "alpha", "shared")
	writeMoreResource(t, root, "beta-agent", "cat/two", domain.TypeAgent, "beta", "shared")
	writeMoreResource(t, root, "gamma-skill", "cat/one", domain.TypeSkill, "gamma")
	c, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	list, err := c.List(ctx, domain.ListFilter{Tag: "shared"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Manifest.ID != "alpha-skill" || list[1].Manifest.ID != "beta-agent" {
		t.Fatalf("tag list = %+v", list)
	}
	if list, err = c.List(ctx, domain.ListFilter{Tag: "alpha"}); err != nil || len(list) != 1 {
		t.Fatalf("alpha tag list = %v, %v", list, err)
	}
	if list, err = c.List(ctx, domain.ListFilter{Tag: "nope"}); err != nil || len(list) != 0 {
		t.Fatalf("unknown tag list = %v, %v", list, err)
	}

	res, err := c.Search(ctx, domain.Query{Tag: "alpha"})
	if err != nil || len(res) != 1 || res[0].Resource.Manifest.ID != "alpha-skill" {
		t.Fatalf("tag search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Category: "cat/two"})
	if err != nil || len(res) != 1 || res[0].Resource.Manifest.ID != "beta-agent" {
		t.Fatalf("category search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Text: "gamma"})
	if err != nil || len(res) != 1 || res[0].Resource.Manifest.ID != "gamma-skill" {
		t.Fatalf("text search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{})
	if err != nil || len(res) != 3 {
		t.Fatalf("empty search = %v, %v", res, err)
	}
	for _, r := range res {
		if r.Score != 0.5 {
			t.Fatalf("empty-text score = %v, want 0.5", r.Score)
		}
	}
	if res[0].Resource.Manifest.ID != "alpha-skill" || res[2].Resource.Manifest.ID != "gamma-skill" {
		t.Fatalf("empty search not sorted by id: %v", res)
	}
	res, err = c.Search(ctx, domain.Query{Limit: 2})
	if err != nil || len(res) != 2 {
		t.Fatalf("limited search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Types: []domain.ResourceType{domain.TypeSkill}})
	if err != nil || len(res) != 2 {
		t.Fatalf("type search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Types: []domain.ResourceType{domain.TypeRule}})
	if err != nil || len(res) != 0 {
		t.Fatalf("non-matching type search = %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Text: "no-such-text"})
	if err != nil || len(res) != 0 {
		t.Fatalf("zero-score search = %v, %v", res, err)
	}

	cats, err := c.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 {
		t.Fatalf("categories = %+v", cats)
	}
	if cats[0].Path != "cat/one" || cats[0].Counts[domain.TypeSkill] != 2 {
		t.Fatalf("cat/one = %+v", cats[0])
	}
	if cats[1].Path != "cat/two" || cats[1].Counts[domain.TypeAgent] != 1 {
		t.Fatalf("cat/two = %+v", cats[1])
	}
}

func TestFSCatalogEmptyRootMore(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	c, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name() != "official" || c.Root() != root {
		t.Fatalf("catalog = %q, %q", c.Name(), c.Root())
	}
	ctx := context.Background()
	if list, err := c.List(ctx, domain.ListFilter{}); err != nil || len(list) != 0 {
		t.Fatalf("list = %v, %v", list, err)
	}
	if cats, err := c.Categories(ctx); err != nil || len(cats) != 0 {
		t.Fatalf("categories = %v, %v", cats, err)
	}
	if res, err := c.Search(ctx, domain.Query{}); err != nil || len(res) != 0 {
		t.Fatalf("search = %v, %v", res, err)
	}
	if _, err := c.Get(ctx, "anything"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Get err = %v, want ErrNotFound", err)
	}
	if _, err := c.Checksum(ctx, "anything"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Checksum err = %v, want ErrNotFound", err)
	}
}

func TestFSCatalogMalformedManifestMore(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "broken")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("id: [broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFS(root); err == nil {
		t.Fatal("expected error for malformed manifest")
	}
}

func TestFSCatalogDuplicateIDMore(t *testing.T) {
	root := t.TempDir()
	writeMoreResource(t, root, "dup", "cat/one", domain.TypeSkill)
	writeMoreResource(t, root, "dup", "cat/two", domain.TypeSkill)
	_, err := NewFS(root)
	if err == nil || !strings.Contains(err.Error(), "duplicate resource id") {
		t.Fatalf("err = %v, want duplicate id error", err)
	}
}

func TestFSCatalogMissingIDMore(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "no-id")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("name: no-id\nfiles: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := NewFS(root)
	if err == nil || !strings.Contains(err.Error(), "has no id") {
		t.Fatalf("err = %v, want missing id error", err)
	}
}

func TestFSCatalogGetVersionCasesMore(t *testing.T) {
	root := t.TempDir()
	writeMoreResource(t, root, "ver-skill", "general", domain.TypeSkill)
	c, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if r, err := c.GetVersion(ctx, "ver-skill", ""); err != nil || r.Manifest.Version != "0.1.0" {
		t.Fatalf("GetVersion empty = %+v, %v", r, err)
	}
	if _, err := c.GetVersion(ctx, "ver-skill", ">=0.1.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetVersion(ctx, "ver-skill", ">=9.0.0"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("err = %v, want ErrVersionConflict", err)
	}
	if _, err := c.GetVersion(ctx, "ver-skill", "bogus"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("err = %v, want ErrVersionConflict for bad constraint", err)
	}
	if _, err := c.GetVersion(ctx, "missing", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if sum, err := c.Checksum(ctx, "ver-skill"); err != nil || sum == "" {
		t.Fatalf("checksum = %q, %v", sum, err)
	}
}

func TestMemoryCatalogAddMore(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	m.Add(resource("x", "0.1.0"))
	if got, err := m.Get(ctx, "x"); err != nil || got.Manifest.Version != "0.1.0" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
	r := resource("y", "0.1.0")
	m.Add(r)
	r.Manifest.Name = "mutated"
	if got, err := m.Get(ctx, "y"); err != nil || got.Manifest.Name == "mutated" {
		t.Fatalf("Add did not clone: %+v, %v", got, err)
	}
	m.Add(resource("x", "0.2.0"))
	if got, err := m.Get(ctx, "x"); err != nil || got.Manifest.Version != "0.2.0" {
		t.Fatalf("Get after replace = %+v, %v", got, err)
	}
	if _, err := m.GetVersion(ctx, "x", ">=9.0.0"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("GetVersion err = %v, want ErrVersionConflict", err)
	}
	if _, err := m.GetVersion(ctx, "missing", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetVersion err = %v, want ErrNotFound", err)
	}
	if _, err := m.Checksum(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Checksum err = %v, want ErrNotFound", err)
	}

	m.Add(domain.Resource{Manifest: domain.Manifest{
		ID: "tagged", Name: "tagged", Version: "0.1.0", Type: domain.TypeRule,
		Category: "general", Description: "tagged resource", Tags: []string{"special"},
	}})
	if res, err := m.Search(ctx, domain.Query{Text: "tagged", Tag: "special"}); err != nil || len(res) != 1 {
		t.Fatalf("tag search = %v, %v", res, err)
	}
	if res, err := m.Search(ctx, domain.Query{Text: "tagged", Tag: "other"}); err != nil || len(res) != 0 {
		t.Fatalf("non-matching tag search = %v, %v", res, err)
	}
	if res, err := m.Search(ctx, domain.Query{Text: "tagged", Category: "nope"}); err != nil || len(res) != 0 {
		t.Fatalf("non-matching category search = %v, %v", res, err)
	}
	if res, err := m.Search(ctx, domain.Query{Types: []domain.ResourceType{domain.TypeRule}}); err != nil || len(res) != 1 {
		t.Fatalf("type search = %v, %v", res, err)
	}
	if res, err := m.Search(ctx, domain.Query{Limit: 1}); err != nil || len(res) != 1 {
		t.Fatalf("limited search = %v, %v", res, err)
	}
	if list, err := m.List(ctx, domain.ListFilter{Tag: "special"}); err != nil || len(list) != 1 {
		t.Fatalf("tag list = %v, %v", list, err)
	}
	if list, err := m.List(ctx, domain.ListFilter{Type: domain.TypeRule}); err != nil || len(list) != 1 {
		t.Fatalf("type list = %v, %v", list, err)
	}
	cats, err := m.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 1 || cats[0].Path != "general" {
		t.Fatalf("categories = %+v", cats)
	}
	if cats[0].Counts[domain.TypeSkill] != 2 || cats[0].Counts[domain.TypeRule] != 1 {
		t.Fatalf("category counts = %+v", cats[0].Counts)
	}
}

func TestCompositeMore(t *testing.T) {
	ctx := context.Background()
	m1 := NewMemory(resource("a", "0.1.0"))
	m2 := NewMemory(resource("b", "0.2.0"))
	c := Composite("layers", m1, m2)
	if c.Name() != "layers" {
		t.Fatalf("name = %q", c.Name())
	}
	if _, err := c.GetVersion(ctx, "a", ">=9.0.0"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("GetVersion err = %v, want ErrVersionConflict", err)
	}
	if _, err := c.GetVersion(ctx, "missing", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetVersion err = %v, want ErrNotFound", err)
	}
	if _, err := c.Checksum(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Checksum err = %v, want ErrNotFound", err)
	}
	cats, err := c.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 1 || cats[0].Path != "general" || cats[0].Counts[domain.TypeSkill] != 2 {
		t.Fatalf("categories = %+v", cats)
	}

	low := domain.Resource{Manifest: domain.Manifest{ID: "dup", Name: "zzz", Type: domain.TypeSkill, Category: "c"}}
	high := domain.Resource{Manifest: domain.Manifest{ID: "dup", Name: "dup", Type: domain.TypeSkill, Category: "c"}}
	scored := Composite("score", NewMemory(low), NewMemory(high))
	res, err := scored.Search(ctx, domain.Query{Text: "dup"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].Score <= 1 {
		t.Fatalf("search = %+v, want higher-scoring duplicate kept", res)
	}
}

type failingCatalog struct{ err error }

func (f failingCatalog) Name() string { return "failing" }
func (f failingCatalog) Get(context.Context, string) (domain.Resource, error) {
	return domain.Resource{}, f.err
}
func (f failingCatalog) GetVersion(context.Context, string, string) (domain.Resource, error) {
	return domain.Resource{}, f.err
}
func (f failingCatalog) List(context.Context, domain.ListFilter) ([]domain.Resource, error) {
	return nil, f.err
}
func (f failingCatalog) Search(context.Context, domain.Query) ([]domain.SearchResult, error) {
	return nil, f.err
}
func (f failingCatalog) Categories(context.Context) ([]domain.Category, error) { return nil, f.err }
func (f failingCatalog) Checksum(context.Context, string) (string, error)      { return "", f.err }

func TestCompositePropagatesErrorsMore(t *testing.T) {
	boom := errors.New("boom")
	c := Composite("broken", failingCatalog{boom})
	ctx := context.Background()
	if _, err := c.List(ctx, domain.ListFilter{}); !errors.Is(err, boom) {
		t.Fatalf("List err = %v", err)
	}
	if _, err := c.Search(ctx, domain.Query{}); !errors.Is(err, boom) {
		t.Fatalf("Search err = %v", err)
	}
	if _, err := c.Categories(ctx); !errors.Is(err, boom) {
		t.Fatalf("Categories err = %v", err)
	}
}

func TestScoreCasesMore(t *testing.T) {
	r := domain.Resource{Manifest: domain.Manifest{
		ID: "Alpha", Name: "Alpha Tool", Description: "does alpha things",
		Tags: []string{"alpha", "alpha-extra"}, Category: "alpha/category",
	}}
	tests := []struct {
		text string
		want float64
	}{
		{"", 0.5},
		{"   ", 0.5},
		{"alpha", 2.5},
		{"ALPHA", 2.5},
		{"missing", 0},
		{"tool", 0.6},
		{"things", 0.4},
		{"alpha-extra", 0.3},
		{"category", 0.2},
	}
	for _, tt := range tests {
		if got := score(r, tt.text); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("score(%q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}
