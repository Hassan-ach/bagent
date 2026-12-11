// Package testcatalog provides an in-memory catalog implementation for use
// by unit tests only. Production code uses catalog.NewFS (filesystem-backed).
package testcatalog

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/Hassan-ach/bagent/internal/semver"
)

// MemoryCatalog is an in-memory catalog used by tests.
type MemoryCatalog struct {
	name      string
	resources map[string]domain.Resource
}

var _ domain.Catalog = (*MemoryCatalog)(nil)

// NewMemory builds a catalog from resources. Later entries win on duplicate id.
func NewMemory(resources ...domain.Resource) *MemoryCatalog {
	c := &MemoryCatalog{name: "memory", resources: map[string]domain.Resource{}}
	for _, r := range resources {
		c.resources[r.Manifest.ID] = r.Clone()
	}
	return c
}

func (c *MemoryCatalog) Add(r domain.Resource) {
	c.resources[r.Manifest.ID] = r.Clone()
}

func (c *MemoryCatalog) Name() string { return c.name }

func (c *MemoryCatalog) Get(_ context.Context, id string) (domain.Resource, error) {
	r, ok := c.resources[id]
	if !ok {
		return domain.Resource{}, fmt.Errorf("%w: %s", domain.ErrNotFound, id)
	}
	return r.Clone(), nil
}

func (c *MemoryCatalog) GetVersion(ctx context.Context, id, constraint string) (domain.Resource, error) {
	r, err := c.Get(ctx, id)
	if err != nil {
		return domain.Resource{}, err
	}
	return matchVersion(r, constraint)
}

func (c *MemoryCatalog) List(_ context.Context, f domain.ListFilter) ([]domain.Resource, error) {
	var out []domain.Resource
	for _, r := range c.resources {
		if matchesFilter(r, f) {
			out = append(out, r.Clone())
		}
	}
	sortByID(out)
	return out, nil
}

func (c *MemoryCatalog) Search(ctx context.Context, q domain.Query) ([]domain.SearchResult, error) {
	var out []domain.SearchResult
	for _, r := range c.resources {
		if len(q.Types) > 0 {
			found := false
			for _, t := range q.Types {
				if r.Manifest.Type == t {
					found = true
				}
			}
			if !found {
				continue
			}
		}
		if q.Category != "" && r.Manifest.Category != q.Category || q.Tag != "" && !hasTag(r, q.Tag) {
			continue
		}
		if s := score(r, q.Text); s > 0 {
			out = append(out, domain.SearchResult{Resource: r.Clone(), Score: s})
		}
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

func hasTag(r domain.Resource, tag string) bool {
	for _, t := range r.Manifest.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

func (c *MemoryCatalog) Categories(_ context.Context) ([]domain.Category, error) {
	byPath := map[string]*domain.Category{}
	for _, r := range c.resources {
		cat, ok := byPath[r.Manifest.Category]
		if !ok {
			cat = &domain.Category{Path: r.Manifest.Category, Counts: map[domain.ResourceType]int{}}
			byPath[cat.Path] = cat
		}
		cat.Counts[r.Manifest.Type]++
	}
	out := make([]domain.Category, 0, len(byPath))
	for _, cat := range byPath {
		out = append(out, *cat)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func (c *MemoryCatalog) Checksum(ctx context.Context, id string) (string, error) {
	r, err := c.Get(ctx, id)
	if err != nil {
		return "", err
	}
	return r.Origin.Checksum, nil
}

func matchVersion(r domain.Resource, constraint string) (domain.Resource, error) {
	if constraint == "" {
		return r, nil
	}
	ok, err := semver.Matches(r.Manifest.Version, constraint)
	if err != nil {
		return domain.Resource{}, fmt.Errorf("%w: %s", domain.ErrVersionConflict, err)
	}
	if !ok {
		return domain.Resource{}, fmt.Errorf("%w: %s version %s does not satisfy %s", domain.ErrVersionConflict, r.Manifest.ID, r.Manifest.Version, constraint)
	}
	return r, nil
}

func score(r domain.Resource, text string) float64 {
	q := strings.TrimSpace(text)
	if q == "" {
		return 0.5
	}
	fields := append([]string{r.Manifest.ID, r.Manifest.Name, r.Manifest.Description, r.Manifest.Category}, r.Manifest.Tags...)
	if !search.Match(q, fields...) {
		return 0
	}
	var s float64
	if strings.EqualFold(r.Manifest.ID, q) {
		s += 1
	}
	if search.Match(q, r.Manifest.Name) {
		s += 0.6
	}
	if search.Match(q, r.Manifest.Description) {
		s += 0.4
	}
	for _, tag := range r.Manifest.Tags {
		if search.Match(q, tag) {
			s += 0.3
			break
		}
	}
	if search.Match(q, r.Manifest.Category) {
		s += 0.2
	}
	if s == 0 {
		s = 0.1
	}
	return s
}

func matchesFilter(r domain.Resource, f domain.ListFilter) bool {
	if f.Type != "" && r.Manifest.Type != f.Type {
		return false
	}
	if f.Category != "" && r.Manifest.Category != f.Category {
		return false
	}
	if f.Tag != "" {
		for _, tag := range r.Manifest.Tags {
			if tag == f.Tag {
				return true
			}
		}
		return false
	}
	return true
}

func sortedResources(m map[string]domain.Resource) []domain.Resource {
	out := make([]domain.Resource, 0, len(m))
	for _, r := range m {
		out = append(out, r)
	}
	sortByID(out)
	return out
}

func sortByID(resources []domain.Resource) {
	for i := 1; i < len(resources); i++ {
		for j := i; j > 0 && resources[j].Manifest.ID < resources[j-1].Manifest.ID; j-- {
			resources[j], resources[j-1] = resources[j-1], resources[j]
		}
	}
}
