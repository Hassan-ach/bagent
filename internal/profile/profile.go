package profile

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"gopkg.in/yaml.v3"
)

type Profile struct {
	ID            string   `yaml:"id"`
	Name          string   `yaml:"name"`
	Description   string   `yaml:"description"`
	Resources     []string `yaml:"resources"`
	FullResources []string `yaml:"full_resources,omitempty"`
	Extends       []string `yaml:"extends,omitempty"`
}

func Load(dir string) (map[string]Profile, error) {
	return loadDir(dir, false)
}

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
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&p); err != nil {
			return nil, fmt.Errorf("parse profile %q: %w", path, err)
		}
		if err := Validate(p); err != nil {
			return nil, fmt.Errorf("load profile %q: %w", path, err)
		}
		if _, dup := out[p.ID]; dup {
			return nil, fmt.Errorf("load profile %q: duplicate profile id %q", path, p.ID)
		}
		out[p.ID] = clone(p)
	}
	return out, nil
}

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Create writes a new profile to dir and returns its path. It never replaces
// a file.
func Create(dir string, p Profile, existing map[string]Profile) (string, error) {
	if !idPattern.MatchString(p.ID) {
		return "", fmt.Errorf("profile id %q: use lowercase letters, digits and single dashes", p.ID)
	}
	if _, ok := existing[p.ID]; ok {
		return "", fmt.Errorf("profile %q already exists", p.ID)
	}
	if err := ValidateWith(p, existing); err != nil {
		return "", err
	}
	if len(p.Resources)+len(p.Extends) == 0 {
		return "", fmt.Errorf("profile %q is empty", p.ID)
	}
	data, err := yaml.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("encode profile %q: %w", p.ID, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create profile %q: %w", p.ID, err)
	}
	path := filepath.Join(dir, p.ID+".yaml")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("create profile %q: %w", p.ID, err)
	}
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path) // ours: O_EXCL proved it did not exist
		return "", fmt.Errorf("write profile %q: %w", p.ID, err)
	}
	return path, nil
}

func clone(p Profile) Profile {
	p.Resources = append([]string(nil), p.Resources...)
	p.FullResources = append([]string(nil), p.FullResources...)
	p.Extends = append([]string(nil), p.Extends...)
	return p
}

func Compose(profiles map[string]Profile, ids []string, full bool) ([]string, error) {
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
		emit := func(resources []string) {
			for _, resource := range resources {
				if _, ok := seenResources[resource]; ok {
					continue
				}
				seenResources[resource] = struct{}{}
				out = append(out, resource)
			}
		}
		emit(p.Resources)
		if full {
			emit(p.FullResources)
		}
		for _, parent := range p.Extends {
			if err := visit(parent); err != nil {
				return fmt.Errorf("profile %q extends %q: %w", id, parent, err)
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

// Validate checks a profile in isolation: it must have an ID, must not
// repeat a resource ID, and FullResources must not repeat Resources (they are
// extras, not a restatement of the default set). Extends references require
// the full profile map and are checked by ValidateAll.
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
	seenFull := make(map[string]struct{}, len(p.FullResources))
	for _, resource := range p.FullResources {
		if _, ok := seen[resource]; ok {
			return fmt.Errorf("profile %q: resource %q is in both resources and full_resources", p.ID, resource)
		}
		if _, ok := seenFull[resource]; ok {
			return fmt.Errorf("profile %q: duplicate full resource %q", p.ID, resource)
		}
		seenFull[resource] = struct{}{}
	}
	return nil
}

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
