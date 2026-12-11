// Package validation enforces manifest and catalog invariants.
package validation

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/semver"
)

// idPattern mirrors the id pattern in schemas/resource.schema.json:
// lowercase letters, digits and hyphens, starting with a letter or digit.
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidID reports whether id is a valid catalog resource id.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// Manifest validates a single manifest and returns all discovered problems.
func Manifest(m domain.Manifest) error {
	var problems []string
	if strings.TrimSpace(m.ID) == "" {
		problems = append(problems, "id is required")
	} else if !idPattern.MatchString(m.ID) {
		problems = append(problems, fmt.Sprintf("id %q must match %s", m.ID, idPattern))
	}
	if strings.TrimSpace(m.Name) == "" {
		problems = append(problems, "name is required")
	}
	if !semver.Valid(m.Version) {
		problems = append(problems, fmt.Sprintf("version %q is not valid semver", m.Version))
	}
	if !m.Type.Valid() {
		problems = append(problems, fmt.Sprintf("type %q is invalid", m.Type))
	}
	if strings.TrimSpace(m.Category) == "" {
		problems = append(problems, "category is required")
	}
	if strings.TrimSpace(m.Description) == "" {
		problems = append(problems, "description is required")
	}
	if len(m.Files) == 0 {
		problems = append(problems, "files must not be empty")
	}
	seen := map[string]bool{}
	for _, f := range m.Files {
		if f == "" || seen[f] {
			problems = append(problems, fmt.Sprintf("duplicate or empty file %q", f))
		}
		seen[f] = true
	}
	// Markdown resources are readable by any harness; only automations
	// (hooks, plugins, MCP configs) carry harness-specific compatibility.
	if m.Type == domain.TypeAutomation && len(m.Compatibility.Harnesses) == 0 {
		problems = append(problems, "compatibility.harnesses must not be empty for automations")
	}
	for _, h := range m.Compatibility.Harnesses {
		if strings.TrimSpace(h.Name) == "" {
			problems = append(problems, "harness name is required")
		}
		if !h.Strategy.Valid() {
			problems = append(problems, fmt.Sprintf("strategy %q is invalid", h.Strategy))
		}
		for _, f := range h.Features {
			if !f.Valid() {
				problems = append(problems, fmt.Sprintf("feature %q is invalid", f))
			}
		}
	}
	for _, d := range m.Dependencies {
		if strings.TrimSpace(d.ID) == "" {
			problems = append(problems, "dependency id is required")
		}
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("%w: %s", domain.ErrInvalidManifest, strings.Join(problems, "; "))
}

// Catalog validates a set of resources and cross-resource references.
func Catalog(resources []domain.Resource) error {
	var problems []string
	byID := make(map[string]domain.Resource, len(resources))
	for _, r := range resources {
		if err := Manifest(r.Manifest); err != nil {
			problems = append(problems, r.Manifest.ID+": "+err.Error())
		}
		if _, exists := byID[r.Manifest.ID]; exists {
			problems = append(problems, "duplicate resource id "+r.Manifest.ID)
		}
		byID[r.Manifest.ID] = r
	}
	for _, r := range resources {
		for _, d := range r.Manifest.Dependencies {
			dep, exists := byID[d.ID]
			if !exists {
				if !d.Optional {
					problems = append(problems, fmt.Sprintf("%s: missing dependency %s", r.Manifest.ID, d.ID))
				}
				continue
			}
			if d.Constraint != "" {
				if _, err := semver.Matches(dep.Manifest.Version, d.Constraint); err != nil {
					problems = append(problems, fmt.Sprintf("%s: bad constraint for %s: %v", r.Manifest.ID, d.ID, err))
				}
			}
		}
	}
	// Dependency cycles pass the reference checks above but cannot be
	// installed, so report them here too.
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	const (
		unvisited = 0
		visiting  = 1
		done      = 2
	)
	state := make(map[string]int, len(byID))
	reported := map[string]bool{}
	var stack []string
	var visit func(id string)
	visit = func(id string) {
		switch state[id] {
		case visiting:
			for i, s := range stack {
				if s != id {
					continue
				}
				members := append([]string(nil), stack[i:]...)
				key := append([]string(nil), members...)
				sort.Strings(key)
				// One message per cycle, however many edges close it.
				if !reported[strings.Join(key, ",")] {
					reported[strings.Join(key, ",")] = true
					cycle := append(members, id)
					problems = append(problems, fmt.Sprintf("%s: dependency cycle %s", id, strings.Join(cycle, " -> ")))
				}
				break
			}
			return
		case done:
			return
		}
		state[id] = visiting
		stack = append(stack, id)
		deps := append([]domain.Dependency(nil), byID[id].Manifest.Dependencies...)
		sort.Slice(deps, func(a, b int) bool { return deps[a].ID < deps[b].ID })
		seen := map[string]bool{}
		for _, d := range deps {
			if seen[d.ID] {
				continue
			}
			seen[d.ID] = true
			if _, exists := byID[d.ID]; exists {
				visit(d.ID)
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = done
	}
	for _, id := range ids {
		visit(id)
	}
	if len(problems) == 0 {
		return nil
	}
	sort.Strings(problems)
	return fmt.Errorf("%w: %s", domain.ErrInvalidManifest, strings.Join(problems, "; "))
}
