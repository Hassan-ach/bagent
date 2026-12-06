package catalog

import (
	"context"
	"fmt"
	"sort"

	"github.com/bagi/bagent/internal/domain"
)

// CompositeCatalog layers multiple catalogs; earlier catalogs take precedence.
type CompositeCatalog struct {
	name string
	cats []domain.Catalog
}

var _ domain.Catalog = (*CompositeCatalog)(nil)

// Composite builds a layered catalog.
func Composite(name string, cats ...domain.Catalog) *CompositeCatalog {
	return &CompositeCatalog{name: name, cats: cats}
}

func (c *CompositeCatalog) Name() string { return c.name }

func (c *CompositeCatalog) Get(ctx context.Context, id string) (domain.Resource, error) {
	for _, cat := range c.cats {
		r, err := cat.Get(ctx, id)
		if err == nil {
			return r, nil
		}
	}
	return domain.Resource{}, fmt.Errorf("%w: %s", domain.ErrNotFound, id)
}

func (c *CompositeCatalog) GetVersion(ctx context.Context, id, constraint string) (domain.Resource, error) {
	r, err := c.Get(ctx, id)
	if err != nil {
		return domain.Resource{}, err
	}
	return matchVersion(r, constraint)
}

func (c *CompositeCatalog) List(ctx context.Context, f domain.ListFilter) ([]domain.Resource, error) {
	seen := map[string]domain.Resource{}
	for _, cat := range c.cats {
		list, err := cat.List(ctx, f)
		if err != nil {
			return nil, err
		}
		for _, r := range list {
			if _, ok := seen[r.Manifest.ID]; !ok {
				seen[r.Manifest.ID] = r
			}
		}
	}
	out := sortedResources(seen)
	return out, nil
}

func (c *CompositeCatalog) Search(ctx context.Context, q domain.Query) ([]domain.SearchResult, error) {
	seen := map[string]domain.SearchResult{}
	for _, cat := range c.cats {
		res, err := cat.Search(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, r := range res {
			if existing, ok := seen[r.Resource.Manifest.ID]; !ok || r.Score > existing.Score {
				seen[r.Resource.Manifest.ID] = r
			}
		}
	}
	out := make([]domain.SearchResult, 0, len(seen))
	for _, r := range seen {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Resource.Manifest.ID < out[j].Resource.Manifest.ID
		}
		return out[i].Score > out[j].Score
	})
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out, nil
}

func (c *CompositeCatalog) Categories(ctx context.Context) ([]domain.Category, error) {
	byPath := map[string]*domain.Category{}
	for _, cat := range c.cats {
		cats, err := cat.Categories(ctx)
		if err != nil {
			return nil, err
		}
		for _, item := range cats {
			target, ok := byPath[item.Path]
			if !ok {
				target = &domain.Category{Path: item.Path, Description: item.Description, Counts: map[domain.ResourceType]int{}}
				byPath[item.Path] = target
			}
			for t, n := range item.Counts {
				target.Counts[t] += n
			}
		}
	}
	out := make([]domain.Category, 0, len(byPath))
	for _, cat := range byPath {
		out = append(out, *cat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func (c *CompositeCatalog) Checksum(ctx context.Context, id string) (string, error) {
	for _, cat := range c.cats {
		sum, err := cat.Checksum(ctx, id)
		if err == nil {
			return sum, nil
		}
	}
	return "", fmt.Errorf("%w: %s", domain.ErrNotFound, id)
}
