package catalog

import (
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/Hassan-ach/bagent/internal/semver"
)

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

// score ranks a resource against query text using the same token matching as
// every other searchable surface (internal/search), then weights the fields
// that matter most: exact ID, name, description, tags, category.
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
		// Every token matched, but spread across fields: keep the resource
		// with a small score instead of dropping it.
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
