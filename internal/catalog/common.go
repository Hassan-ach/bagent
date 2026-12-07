package catalog

import (
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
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

func score(r domain.Resource, text string) float64 {
	q := strings.ToLower(strings.TrimSpace(text))
	if q == "" {
		return 0.5
	}
	var score float64
	if strings.EqualFold(r.Manifest.ID, q) {
		score += 1
	}
	if strings.Contains(strings.ToLower(r.Manifest.Name), q) {
		score += 0.6
	}
	if strings.Contains(strings.ToLower(r.Manifest.Description), q) {
		score += 0.4
	}
	for _, tag := range r.Manifest.Tags {
		if strings.Contains(strings.ToLower(tag), q) {
			score += 0.3
			break
		}
	}
	if strings.Contains(strings.ToLower(r.Manifest.Category), q) {
		score += 0.2
	}
	return score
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
