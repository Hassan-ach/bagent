package profile

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

const (
	baseProfile = `id: base
name: Base
description: Shared foundation.
resources:
  - specification
  - planning
  - tdd-workflow
full_resources:
  - extra-resource
`
	childProfile = `id: child
name: Child
description: Extends base.
extends:
  - base
resources:
  - tdd-workflow
  - code-review
`
	grandchildProfile = `id: grandchild
name: Grandchild
description: Extends child.
extends:
  - child
resources:
  - security-review
`
)

func writeProfileFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write fixture %q: %v", name, err)
		}
	}
	return dir
}

func TestLoad(t *testing.T) {
	dir := writeProfileFiles(t, map[string]string{
		"base.yaml":       baseProfile,
		"child.yaml":      childProfile,
		"grandchild.yaml": grandchildProfile,
		"notes.txt":       "not a profile",
	})

	profiles, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(profiles) != 3 {
		t.Fatalf("Load() returned %d profiles, want 3", len(profiles))
	}

	child := profiles["child"]
	if child.ID != "child" || child.Name != "Child" || child.Description != "Extends base." {
		t.Errorf("child metadata = %+v", child)
	}
	if !reflect.DeepEqual(child.Resources, []string{"tdd-workflow", "code-review"}) {
		t.Errorf("child.Resources = %v", child.Resources)
	}
	if !reflect.DeepEqual(child.Extends, []string{"base"}) {
		t.Errorf("child.Extends = %v", child.Extends)
	}
	if !reflect.DeepEqual(profiles["base"].FullResources, []string{"extra-resource"}) {
		t.Errorf("base.FullResources = %v", profiles["base"].FullResources)
	}
}

func TestLoadEmptyDir(t *testing.T) {
	profiles, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(profiles) != 0 {
		t.Errorf("Load() = %v, want empty map", profiles)
	}
}

func TestLoadMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	got, err := Load(dir)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Load() = %v, want empty map for missing directory", got)
	}
	if _, err := LoadRequired(dir); err == nil {
		t.Fatal("LoadRequired() error = nil, want an error for a missing directory")
	} else if !strings.Contains(err.Error(), dir) {
		t.Errorf("error %q does not include the directory path", err)
	}
}

func TestLoadMalformedYAML(t *testing.T) {
	dir := writeProfileFiles(t, map[string]string{"bad.yaml": "resources: [unclosed\n"})
	if _, err := Load(dir); err == nil {
		t.Fatal("Load() error = nil, want an error for malformed YAML")
	} else if !strings.Contains(err.Error(), "bad.yaml") {
		t.Errorf("error %q does not include the file path", err)
	}
}

func TestLoadRejectsInvalidProfiles(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name:  "unknown field",
			files: map[string]string{"base.yaml": "id: base\nfull_resource:\n  - typo\n"},
			want:  "full_resource",
		},
		{
			name:  "duplicate id",
			files: map[string]string{"a.yaml": "id: base\n", "b.yaml": "id: base\n"},
			want:  "duplicate profile id",
		},
		{
			name:  "missing id",
			files: map[string]string{"a.yaml": "resources:\n  - x\n"},
			want:  "profile id is empty",
		},
		{
			name:  "full repeats a default resource",
			files: map[string]string{"a.yaml": "id: base\nresources:\n  - x\nfull_resources:\n  - x\n"},
			want:  "in both resources and full_resources",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(writeProfileFiles(t, tt.files))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load() error = %v, want it to mention %q", err, tt.want)
			}
		})
	}
}

func TestCloneCopiesSlices(t *testing.T) {
	p := Profile{
		ID:            "base",
		Resources:     []string{"specification"},
		FullResources: []string{"planning"},
		Extends:       []string{"other"},
	}
	c := clone(p)
	c.Resources[0] = "mutated"
	c.FullResources[0] = "mutated"
	c.Extends[0] = "mutated"

	if p.Resources[0] != "specification" || p.FullResources[0] != "planning" || p.Extends[0] != "other" {
		t.Errorf("clone() shares slices with the original: %+v", p)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		profile Profile
		wantErr bool
	}{
		{
			name:    "valid",
			profile: Profile{ID: "base", Resources: []string{"specification", "planning"}},
		},
		{
			name:    "valid with extends and no resources",
			profile: Profile{ID: "child", Extends: []string{"base"}},
		},
		{
			name:    "empty id",
			profile: Profile{Resources: []string{"specification"}},
			wantErr: true,
		},
		{
			name:    "whitespace id",
			profile: Profile{ID: "  ", Resources: []string{"specification"}},
			wantErr: true,
		},
		{
			name:    "duplicate resources",
			profile: Profile{ID: "base", Resources: []string{"specification", "planning", "specification"}},
			wantErr: true,
		},
		{
			name:    "valid with full resources",
			profile: Profile{ID: "base", Resources: []string{"specification"}, FullResources: []string{"planning"}},
		},
		{
			name:    "duplicate full resources",
			profile: Profile{ID: "base", FullResources: []string{"planning", "planning"}},
			wantErr: true,
		},
		{
			name:    "full repeats a default resource",
			profile: Profile{ID: "base", Resources: []string{"specification"}, FullResources: []string{"specification"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.profile)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateAll(t *testing.T) {
	tests := []struct {
		name     string
		profiles map[string]Profile
		wantErr  bool
	}{
		{
			name: "all valid",
			profiles: map[string]Profile{
				"base":  {ID: "base", Resources: []string{"specification"}},
				"child": {ID: "child", Extends: []string{"base"}},
			},
		},
		{
			name: "unknown extends reference",
			profiles: map[string]Profile{
				"child": {ID: "child", Extends: []string{"missing"}},
			},
			wantErr: true,
		},
		{
			name: "invalid member profile",
			profiles: map[string]Profile{
				"base": {ID: "base", Resources: []string{"a", "a"}},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAll(tt.profiles)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateAll() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.name == "unknown extends reference" && !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("ValidateAll() error = %v, want it to wrap domain.ErrNotFound", err)
			}
		})
	}
}

func TestCompose(t *testing.T) {
	profiles := map[string]Profile{
		"base":       {ID: "base", Resources: []string{"specification", "planning", "tdd-workflow"}, FullResources: []string{"base-extra"}},
		"child":      {ID: "child", Extends: []string{"base"}, Resources: []string{"tdd-workflow", "code-review"}, FullResources: []string{"child-extra", "base-extra"}},
		"grandchild": {ID: "grandchild", Extends: []string{"child"}, Resources: []string{"security-review", "specification"}},
		"other":      {ID: "other", Resources: []string{"git-workflow"}},
	}

	tests := []struct {
		name    string
		ids     []string
		full    bool
		want    []string
		wantErr bool
	}{
		{
			name: "empty selection",
			ids:  nil,
			want: []string{},
		},
		{
			name: "single profile",
			ids:  []string{"base"},
			want: []string{"specification", "planning", "tdd-workflow"},
		},
		{
			name: "full appends extras after resources",
			ids:  []string{"base"},
			full: true,
			want: []string{"specification", "planning", "tdd-workflow", "base-extra"},
		},
		{
			name: "full deduplicates extras across the extends chain",
			ids:  []string{"child"},
			full: true,
			want: []string{"tdd-workflow", "code-review", "child-extra", "base-extra", "specification", "planning"},
		},
		{
			name: "deduplicates resources",
			ids:  []string{"child"},
			want: []string{"tdd-workflow", "code-review", "specification", "planning"},
		},
		{
			name: "recursive extends",
			ids:  []string{"grandchild"},
			want: []string{"security-review", "specification", "tdd-workflow", "code-review", "planning"},
		},
		{
			name: "explicit ids come first in declaration order",
			ids:  []string{"other", "child"},
			want: []string{"git-workflow", "tdd-workflow", "code-review", "specification", "planning"},
		},
		{
			name: "explicit selection wins over extends ordering",
			ids:  []string{"child", "base"},
			want: []string{"tdd-workflow", "code-review", "specification", "planning"},
		},
		{
			name:    "unknown profile",
			ids:     []string{"missing"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Compose(profiles, tt.ids, tt.full)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Compose() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if !errors.Is(err, domain.ErrNotFound) {
					t.Errorf("Compose() error = %v, want it to wrap domain.ErrNotFound", err)
				}
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Compose() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestComposeCycleDetection(t *testing.T) {
	tests := []struct {
		name     string
		profiles map[string]Profile
		ids      []string
	}{
		{
			name: "two-profile cycle",
			profiles: map[string]Profile{
				"a": {ID: "a", Extends: []string{"b"}, Resources: []string{"a-resource"}},
				"b": {ID: "b", Extends: []string{"a"}, Resources: []string{"b-resource"}},
			},
			ids: []string{"a"},
		},
		{
			name: "self extends",
			profiles: map[string]Profile{
				"a": {ID: "a", Extends: []string{"a"}},
			},
			ids: []string{"a"},
		},
		{
			name: "three-profile cycle",
			profiles: map[string]Profile{
				"a": {ID: "a", Extends: []string{"b"}},
				"b": {ID: "b", Extends: []string{"c"}},
				"c": {ID: "c", Extends: []string{"a"}},
			},
			ids: []string{"a"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Compose(tt.profiles, tt.ids, false)
			if err == nil {
				t.Fatalf("Compose() = %v, want a cycle error", got)
			}
			if !errors.Is(err, domain.ErrCycle) {
				t.Errorf("Compose() error = %v, want it to wrap domain.ErrCycle", err)
			}
			if got != nil {
				t.Errorf("Compose() = %v on error, want nil", got)
			}
		})
	}
}

func TestComposeDoesNotMutateInput(t *testing.T) {
	profiles := map[string]Profile{
		"base":  {ID: "base", Resources: []string{"specification"}},
		"child": {ID: "child", Extends: []string{"base"}, Resources: []string{"code-review"}},
	}
	before := make(map[string]Profile, len(profiles))
	for id, p := range profiles {
		before[id] = p
	}

	got, err := Compose(profiles, []string{"child", "base"}, true)
	if err != nil {
		t.Fatalf("Compose() error = %v", err)
	}
	if !reflect.DeepEqual(profiles, before) {
		t.Errorf("Compose() mutated the profiles map: got %v, want %v", profiles, before)
	}
	got[0] = "mutated"
	if profiles["child"].Resources[0] != "code-review" {
		t.Error("Compose() returned a slice sharing storage with the profile")
	}
}

func TestBundledProfiles(t *testing.T) {
	profiles, err := Load("../../catalog/profiles")
	if err != nil {
		t.Fatalf("Load(../../profiles) error = %v", err)
	}
	if err := ValidateAll(profiles); err != nil {
		t.Fatalf("ValidateAll() error = %v", err)
	}
	for _, id := range []string{"rust-backend", "java-spring-boot", "distributed-systems", "full-stack", "go-backend", "pstack", "mattpocock-skills", "addyosmani-agent-skills"} {
		if _, ok := profiles[id]; !ok {
			t.Errorf("bundled profile %q is missing", id)
		}
	}
	got, err := Compose(profiles, []string{"full-stack"}, false)
	if err != nil {
		t.Fatalf("Compose(full-stack) error = %v", err)
	}
	if !containsString(got, "typescript-patterns") || !containsString(got, "golang-patterns") {
		t.Errorf("Compose(full-stack) = %v, want both frontend and Go resources", got)
	}
	for id, p := range profiles {
		if len(p.FullResources) == 0 {
			continue
		}
		defaults, err := Compose(profiles, []string{id}, false)
		if err != nil {
			t.Fatalf("Compose(%s) error = %v", id, err)
		}
		for _, extra := range p.FullResources {
			if containsString(defaults, extra) {
				t.Errorf("Compose(%s) without --full included extra %q", id, extra)
			}
		}
		full, err := Compose(profiles, []string{id}, true)
		if err != nil {
			t.Fatalf("Compose(%s, full) error = %v", id, err)
		}
		for _, want := range append(append([]string{}, p.Resources...), p.FullResources...) {
			if !containsString(full, want) {
				t.Errorf("Compose(%s, full) = %v, missing %q", id, full, want)
			}
		}
	}
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func TestCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profiles")
	base := map[string]Profile{"core": {ID: "core", Resources: []string{"a"}}}
	p := Profile{ID: "mine", Name: "Mine: #1", Description: "x", Extends: []string{"core"}, Resources: []string{"b"}}
	path, err := Create(dir, p, base)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil || got["mine"].Name != p.Name || len(got["mine"].Extends) != 1 {
		t.Fatalf("%+v, %v", got, err)
	}
	before, _ := os.ReadFile(path)
	bad := []Profile{
		p, // the file exists
		{ID: "core", Resources: []string{"b"}},
		{ID: "../evil", Resources: []string{"b"}},
		{ID: "empty"},
		{ID: "orphan", Extends: []string{"nope"}},
	}
	for _, b := range bad {
		if _, err := Create(dir, b, base); err == nil {
			t.Errorf("%q must be refused", b.ID)
		}
	}
	after, _ := os.ReadFile(path)
	entries, _ := os.ReadDir(dir)
	if string(before) != string(after) || len(entries) != 1 {
		t.Fatal("a refused profile must leave the directory alone")
	}
}
