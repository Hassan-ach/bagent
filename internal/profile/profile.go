// Package profile loads and composes predefined resource collections.
package profile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"gopkg.in/yaml.v3"
)

// Profile is a named, reusable collection of canonical resource IDs. A
// profile may extend other profiles; their resources are appended during
// composition.
type Profile struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Resources   []string `yaml:"resources"`
	Extends     []string `yaml:"extends,omitempty"`
}

// Load reads every *.yaml file in dir. A missing dir yields an empty map.
func Load(dir string) (map[string]Profile, error) {
	return loadDir(dir, false)
}

// LoadRequired reads every *.yaml file in dir and reports a missing directory
// as an error. Use when the path was given explicitly.
func LoadRequired(dir string) (map[string]Profile, error) {
	return loadDir(dir, true)
}

func loadDir(dir string, requireDir bool) (map[string]Profile, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		if requireDir {
			return nil, fmt.Errorf("load profiles from %q: %w", dir, err)
		}
		return map[string]Profile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load profiles from %q: %w", dir, err)
	}

	out := make(map[string]Profile, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("load profile %q: %w", path, err)
		}
		var p Profile
		if err := yaml.Unmarshal(data, &p); err != nil {
			return nil, fmt.Errorf("parse profile %q: %w", path, err)
		}
		out[p.ID] = clone(p)
	}
	return out, nil
}

func clone(p Profile) Profile {
	p.Resources = append([]string(nil), p.Resources...)
	p.Extends = append([]string(nil), p.Extends...)
	return p
}

// Compose expands the selected profile IDs into a deduplicated list of
// resource IDs. Explicitly selected profiles are emitted first, in id order;
// resources inherited through Extends follow in declaration order. Cycles and
// unknown references are reported as errors.
func Compose(profiles map[string]Profile, ids []string) ([]string, error) {
	out := make([]string, 0)
	seenResources := make(map[string]struct{})
	seenProfiles := make(map[string]struct{})
	onStack := make(map[string]struct{})

	var visit func(string) error
	visit = func(id string) error {
		if _, ok := onStack[id]; ok {
			return fmt.Errorf("profile %q: %w", id, domain.ErrCycle)
		}
		if _, ok := seenProfiles[id]; ok {
			return nil
		}
		p, ok := profiles[id]
		if !ok {
			return fmt.Errorf("profile %q: %w", id, domain.ErrNotFound)
		}

		onStack[id] = struct{}{}
		for _, resource := range p.Resources {
			if _, ok := seenResources[resource]; ok {
				continue
			}
			seenResources[resource] = struct{}{}
			out = append(out, resource)
		}
		for _, parent := range p.Extends {
			if err := visit(parent); err != nil {
				return err
			}
		}
		delete(onStack, id)
		seenProfiles[id] = struct{}{}
		return nil
	}

	for _, id := range ids {
		if err := visit(id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Validate checks a profile in isolation: it must have an ID and must not
// repeat a resource ID. Extends references require the full profile map and
// are checked by ValidateAll.
func Validate(p Profile) error {
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("profile id is empty")
	}
	seen := make(map[string]struct{}, len(p.Resources))
	for _, resource := range p.Resources {
		if _, ok := seen[resource]; ok {
			return fmt.Errorf("profile %q: duplicate resource %q", p.ID, resource)
		}
		seen[resource] = struct{}{}
	}
	return nil
}

// ValidateWith validates p and resolves its Extends references against the
// supplied profile map.
func ValidateWith(p Profile, profiles map[string]Profile) error {
	if err := Validate(p); err != nil {
		return err
	}
	for _, parent := range p.Extends {
		if _, ok := profiles[parent]; !ok {
			return fmt.Errorf("profile %q: extends %q: %w", p.ID, parent, domain.ErrNotFound)
		}
	}
	return nil
}

// ValidateAll validates every profile, including extends references, in a
// deterministic (ID-sorted) order.
func ValidateAll(profiles map[string]Profile) error {
	ids := make([]string, 0, len(profiles))
	for id := range profiles {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := ValidateWith(profiles[id], profiles); err != nil {
			return fmt.Errorf("validate profile %q: %w", id, err)
		}
	}
	return nil
}
