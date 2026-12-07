package catalog

import (
	"context"
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/domain"
)

// Multi layers several catalogs. Earlier catalogs win on duplicate IDs.
type Multi struct {
	name     string
	catalogs []domain.Catalog
}

var _ domain.Catalog = (*Multi)(nil)

// NewMulti combines catalogs into one source.
func NewMulti(name string, catalogs ...domain.Catalog) *Multi {
	return &Multi{name: name, catalogs: catalogs}
}

// Name returns the combined catalog name.
func (m *Multi) Name() string { return m.name }

// Get returns the first matching resource across the layers.
func (m *Multi) Get(ctx context.Context, id string) (domain.Resource, error) {
	for _, c := range m.catalogs {
		r, err := c.Get(ctx, id)
		if err == nil {
			return r, nil
		}
	}
	return domain.Resource{}, fmt.Errorf("%w: %s", domain.ErrNotFound, id)
}

// GetVersion returns a resource whose version satisfies constraint.
func (m *Multi) GetVersion(ctx context.Context, id, constraint string) (domain.Resource, error) {
	r, err := m.Get(ctx, id)
	if err != nil {
		return domain.Resource{}, err
	}
	return matchVersion(r, constraint)
}

// List returns the union of all layers, deduplicated by ID. The first layer
// wins even when a lower layer's copy would match the filter.
func (m *Multi) List(ctx context.Context, f domain.ListFilter) ([]domain.Resource, error) {
	seen := map[string]bool{}
	var out []domain.Resource
	for _, c := range m.catalogs {
		resources, err := c.List(ctx, domain.ListFilter{})
		if err != nil {
			return nil, err
		}
		for _, r := range resources {
			if seen[r.Manifest.ID] {
				continue
			}
			seen[r.Manifest.ID] = true
			if matchesFilter(r, f) {
				out = append(out, r)
			}
		}
	}
	sortByID(out)
	return out, nil
}

// Search merges search results, keeping the highest score per ID.
func (m *Multi) Search(ctx context.Context, q domain.Query) ([]domain.SearchResult, error) {
	best := map[string]domain.SearchResult{}
	for _, c := range m.catalogs {
		results, err := c.Search(ctx, q)
		if err != nil {
			return nil, err
		}
		for _, r := range results {
			id := r.Resource.Manifest.ID
			if existing, ok := best[id]; !ok || r.Score > existing.Score {
				best[id] = r
			}
		}
	}
	out := make([]domain.SearchResult, 0, len(best))
	for _, r := range best {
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

// Categories merges category counts across the layers.
func (m *Multi) Categories(ctx context.Context) ([]domain.Category, error) {
	byPath := map[string]*domain.Category{}
	for _, c := range m.catalogs {
		categories, err := c.Categories(ctx)
		if err != nil {
			return nil, err
		}
		for _, cat := range categories {
			existing, ok := byPath[cat.Path]
			if !ok {
				existing = &domain.Category{Path: cat.Path, Description: cat.Description, Counts: map[domain.ResourceType]int{}}
				byPath[cat.Path] = existing
			}
			for typ, n := range cat.Counts {
				existing.Counts[typ] += n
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

// Checksum returns the content checksum of a resource.
func (m *Multi) Checksum(ctx context.Context, id string) (string, error) {
	r, err := m.Get(ctx, id)
	if err != nil {
		return "", err
	}
	return r.Origin.Checksum, nil
}
