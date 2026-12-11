package catalog

import (
	"context"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/testcatalog"
)

func multiTestResource(id string, typ domain.ResourceType, category string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id, Version: "1.0.0", Type: typ, Category: category,
			Files: []string{"x.md"},
		},
		Content: domain.Content{Body: "# " + id, Files: map[string][]byte{"x.md": []byte("# " + id)}},
		Origin:  domain.Origin{Catalog: "test", Checksum: "sum-" + id},
	}
}

func TestMultiCatalog(t *testing.T) {
	ctx := context.Background()
	first := testcatalog.NewMemory(multiTestResource("a", domain.TypeSkill, "cat1"), multiTestResource("dup", domain.TypeSkill, "cat1"))
	second := testcatalog.NewMemory(multiTestResource("b", domain.TypeAgent, "cat2"), multiTestResource("dup", domain.TypeAgent, "cat2"))
	m := NewMulti("merged", first, second)
	if m.Name() != "merged" {
		t.Fatalf("Name() = %q", m.Name())
	}

	// Get: the first layer wins on duplicate ids.
	r, err := m.Get(ctx, "dup")
	if err != nil || r.Manifest.Type != domain.TypeSkill {
		t.Fatalf("Get(dup) = %+v, %v", r, err)
	}
	if _, err := m.Get(ctx, "missing"); err == nil {
		t.Fatal("expected an error for a missing resource")
	}
	if _, err := m.GetVersion(ctx, "a", ">=1.0.0"); err != nil {
		t.Fatalf("GetVersion: %v", err)
	}
	if _, err := m.GetVersion(ctx, "a", ">2.0.0"); err == nil {
		t.Fatal("expected a version conflict")
	}

	// List: the union, deduplicated by id.
	list, err := m.List(ctx, domain.ListFilter{})
	if err != nil || len(list) != 3 {
		t.Fatalf("List = %v, %v", list, err)
	}
	agents, err := m.List(ctx, domain.ListFilter{Type: domain.TypeAgent})
	if err != nil || len(agents) != 1 || agents[0].Manifest.ID != "b" {
		t.Fatalf("List(agent) = %v, %v", agents, err)
	}

	// Search: merged and limited.
	results, err := m.Search(ctx, domain.Query{Text: ""})
	if err != nil || len(results) != 3 {
		t.Fatalf("Search = %v, %v", results, err)
	}
	limited, err := m.Search(ctx, domain.Query{Text: "", Limit: 2})
	if err != nil || len(limited) != 2 {
		t.Fatalf("Search(limit) = %v, %v", limited, err)
	}

	// Categories: merged by path.
	categories, err := m.Categories(ctx)
	if err != nil || len(categories) != 2 {
		t.Fatalf("Categories = %v, %v", categories, err)
	}

	sum, err := m.Checksum(ctx, "a")
	if err != nil || sum != "sum-a" {
		t.Fatalf("Checksum = %q, %v", sum, err)
	}
	if _, err := m.Checksum(ctx, "missing"); err == nil {
		t.Fatal("expected an error for a missing checksum")
	}
}
