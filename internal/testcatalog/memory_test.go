package testcatalog

import (
	"context"
	"errors"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func sample(id string, typ domain.ResourceType, category string, tags ...string) domain.Resource {
	return domain.Resource{
		Manifest: domain.Manifest{
			ID: id, Name: id + " name", Version: "1.2.3", Type: typ,
			Category: category, Description: id + " description", Tags: tags,
		},
		Origin: domain.Origin{Checksum: "sum-" + id},
	}
}

func TestMemoryCatalogLookup(t *testing.T) {
	ctx := context.Background()
	c := NewMemory(sample("alpha", domain.TypeSkill, "general", "go"), sample("beta", domain.TypeAgent, "review", "sec"))
	if c.Name() != "memory" {
		t.Fatalf("name = %q", c.Name())
	}
	if r, err := c.Get(ctx, "alpha"); err != nil || r.Manifest.ID != "alpha" {
		t.Fatalf("Get = %+v, %v", r, err)
	}
	if _, err := c.Get(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing Get error = %v", err)
	}

	c.Add(sample("gamma", domain.TypeSkill, "general"))
	if r, err := c.Get(ctx, "gamma"); err != nil || r.Manifest.ID != "gamma" {
		t.Fatalf("Get after Add = %+v, %v", r, err)
	}

	if r, err := c.GetVersion(ctx, "alpha", ""); err != nil || r.Manifest.ID != "alpha" {
		t.Fatalf("GetVersion empty = %+v, %v", r, err)
	}
	if _, err := c.GetVersion(ctx, "alpha", ">=1.0.0"); err != nil {
		t.Fatalf("GetVersion matching = %v", err)
	}
	if _, err := c.GetVersion(ctx, "alpha", ">=2.0.0"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("GetVersion conflict = %v", err)
	}
	if _, err := c.GetVersion(ctx, "alpha", "not-a-range"); !errors.Is(err, domain.ErrVersionConflict) {
		t.Fatalf("GetVersion invalid range = %v", err)
	}
	if sum, err := c.Checksum(ctx, "alpha"); err != nil || sum != "sum-alpha" {
		t.Fatalf("Checksum = %q, %v", sum, err)
	}
	if _, err := c.Checksum(ctx, "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing Checksum error = %v", err)
	}
}

func TestMemoryCatalogList(t *testing.T) {
	ctx := context.Background()
	c := NewMemory(sample("alpha", domain.TypeSkill, "general", "go"), sample("beta", domain.TypeAgent, "review", "sec"))
	cases := []struct {
		filter domain.ListFilter
		want   []string
	}{
		{domain.ListFilter{}, []string{"alpha", "beta"}},
		{domain.ListFilter{Type: domain.TypeAgent}, []string{"beta"}},
		{domain.ListFilter{Category: "general"}, []string{"alpha"}},
		{domain.ListFilter{Tag: "go"}, []string{"alpha"}},
		{domain.ListFilter{Tag: "missing"}, nil},
	}
	for _, tc := range cases {
		got, err := c.List(ctx, tc.filter)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("List(%+v) = %d resources, want %v", tc.filter, len(got), tc.want)
		}
		for i, id := range tc.want {
			if got[i].Manifest.ID != id {
				t.Fatalf("List(%+v)[%d] = %s, want %s", tc.filter, i, got[i].Manifest.ID, id)
			}
		}
	}
}

func TestMemoryCatalogSearch(t *testing.T) {
	ctx := context.Background()
	c := NewMemory(sample("alpha", domain.TypeSkill, "general", "go"), sample("beta", domain.TypeAgent, "review", "sec"))

	res, err := c.Search(ctx, domain.Query{Text: "alpha"})
	if err != nil || len(res) != 1 || res[0].Resource.Manifest.ID != "alpha" {
		t.Fatalf("Search alpha = %+v, %v", res, err)
	}
	if res, _ := c.Search(ctx, domain.Query{Types: []domain.ResourceType{domain.TypeAgent}}); len(res) != 1 || res[0].Resource.Manifest.ID != "beta" {
		t.Fatalf("Search by type = %+v", res)
	}
	if res, _ := c.Search(ctx, domain.Query{Category: "general", Tag: "go"}); len(res) != 1 || res[0].Resource.Manifest.ID != "alpha" {
		t.Fatalf("Search by category/tag = %+v", res)
	}
	if res, _ := c.Search(ctx, domain.Query{Text: "nothing-matches"}); len(res) != 0 {
		t.Fatalf("Search with no match = %+v", res)
	}
	if res, _ := c.Search(ctx, domain.Query{Limit: 1}); len(res) != 1 {
		t.Fatalf("Search limit = %+v", res)
	}
}

func TestMemoryCatalogCategories(t *testing.T) {
	ctx := context.Background()
	c := NewMemory(sample("alpha", domain.TypeSkill, "general"), sample("beta", domain.TypeAgent, "general"))
	cats, err := c.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 1 || cats[0].Path != "general" || cats[0].Counts[domain.TypeSkill] != 1 || cats[0].Counts[domain.TypeAgent] != 1 {
		t.Fatalf("categories = %+v", cats)
	}
}
