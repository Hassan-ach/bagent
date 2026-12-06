package catalog

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/domain"
)

func writeResource(t *testing.T, root, id, category string, typ domain.ResourceType) {
	t.Helper()
	bodyName := "SKILL.md"
	if typ != domain.TypeSkill {
		bodyName = id + ".md"
	}
	dir := filepath.Join(root, filepath.FromSlash(category), typ.Plural(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	m := domain.Manifest{
		ID: id, Name: id, Version: "0.1.0", Type: typ, Category: category,
		Description: "resource " + id + " for testing", Tags: []string{string(typ)},
		Files: []string{bodyName},
		Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{
			{Name: "opencode", Strategy: domain.StrategyNative},
		}},
	}
	writeYAML(t, filepath.Join(dir, "manifest.yaml"), m)
	if err := os.WriteFile(filepath.Join(dir, bodyName), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeYAML(t *testing.T, path string, m domain.Manifest) {
	t.Helper()
	var b strings.Builder
	b.WriteString("id: " + m.ID + "\n")
	b.WriteString("name: " + m.Name + "\n")
	b.WriteString("version: " + m.Version + "\n")
	b.WriteString("type: " + string(m.Type) + "\n")
	b.WriteString("category: " + m.Category + "\n")
	b.WriteString("description: " + m.Description + "\n")
	b.WriteString("files:\n  - " + m.Files[0] + "\n")
	b.WriteString("compatibility:\n  harnesses:\n    - name: opencode\n      strategy: native\n")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFSCatalog(t *testing.T) {
	root := t.TempDir()
	writeResource(t, root, "golang-patterns", "languages/go", domain.TypeSkill)
	writeResource(t, root, "tdd-workflow", "testing/tdd", domain.TypeSkill)
	writeResource(t, root, "planner", "planning/task-breakdown", domain.TypeAgent)
	c, err := NewFS(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if c.Name() != "official" {
		t.Fatalf("name = %q", c.Name())
	}
	r, err := c.Get(ctx, "golang-patterns")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.Category != "languages/go" || r.Content.Body != "# golang-patterns\n" {
		t.Fatalf("unexpected resource: %+v", r)
	}
	if _, err := c.Get(ctx, "missing"); err == nil {
		t.Fatal("expected ErrNotFound")
	}
	list, err := c.List(ctx, domain.ListFilter{Type: domain.TypeSkill})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("skill count = %d", len(list))
	}
	list, err = c.List(ctx, domain.ListFilter{Category: "languages/go"})
	if err != nil || len(list) != 1 {
		t.Fatalf("category filter: %v, %v", list, err)
	}
	res, err := c.Search(ctx, domain.Query{Text: "tdd"})
	if err != nil || len(res) == 0 {
		t.Fatalf("search: %v, %v", res, err)
	}
	res, err = c.Search(ctx, domain.Query{Text: "golang", Types: []domain.ResourceType{domain.TypeAgent}})
	if err != nil || len(res) != 0 {
		t.Fatalf("type-filtered search: %v, %v", res, err)
	}
	cats, err := c.Categories(ctx)
	if err != nil || len(cats) != 3 {
		t.Fatalf("categories: %v, %v", cats, err)
	}
	sum, err := c.Checksum(ctx, "tdd-workflow")
	if err != nil || sum == "" {
		t.Fatalf("checksum: %q, %v", sum, err)
	}
	if _, err := c.GetVersion(ctx, "golang-patterns", ">=0.1.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetVersion(ctx, "golang-patterns", ">=9.0.0"); err == nil {
		t.Fatal("expected version constraint failure")
	}
}

func TestCompositeAndMemory(t *testing.T) {
	ctx := context.Background()
	m1 := NewMemory(resource("a", "0.1.0"))
	m2 := NewMemory(resource("b", "0.2.0"), resource("a", "0.9.0"))
	c := Composite("composite", m1, m2)
	if _, err := c.Get(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	list, err := c.List(ctx, domain.ListFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("expected dedupe to 2 resources, got %d", len(list))
	}
	res, err := c.Search(ctx, domain.Query{Text: "b", Limit: 1})
	if err != nil || len(res) != 1 {
		t.Fatalf("search: %v, %v", res, err)
	}
	if _, err := c.Categories(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Checksum(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "missing"); err == nil {
		t.Fatal("expected not found")
	}
}

func resource(id, version string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id, Version: version, Type: domain.TypeSkill,
			Category: "general", Description: "resource " + id,
			Files:         []string{"SKILL.md"},
			Compatibility: domain.Compatibility{Harnesses: []domain.HarnessCapability{{Name: "opencode", Strategy: domain.StrategyNative}}},
		},
		Content: domain.Content{Body: "# " + id, Files: map[string][]byte{"SKILL.md": []byte("# " + id)}},
		Origin:  domain.Origin{Catalog: "test", Path: id, Checksum: "sum-" + id},
	}
}
