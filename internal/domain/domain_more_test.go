package domain

import (
	"errors"
	"testing"
)

func TestResourceTypeValidMore(t *testing.T) {
	for _, typ := range []ResourceType{TypeSkill, TypeAgent, TypeCommand, TypeRule, TypeWorkflow} {
		if !typ.Valid() {
			t.Errorf("%q should be valid", typ)
		}
	}
	for _, typ := range []ResourceType{"", "plugin", "Skills", "unknown"} {
		if typ.Valid() {
			t.Errorf("%q should be invalid", typ)
		}
	}
}

func TestResourceTypePluralMore(t *testing.T) {
	tests := map[ResourceType]string{
		TypeSkill:    "skills",
		TypeAgent:    "agents",
		TypeCommand:  "commands",
		TypeRule:     "rules",
		TypeWorkflow: "workflows",
	}
	for typ, want := range tests {
		if got := typ.Plural(); got != want {
			t.Errorf("%q.Plural() = %q, want %q", typ, got, want)
		}
	}
}

func TestParseResourceTypeMore(t *testing.T) {
	tests := []struct {
		in      string
		want    ResourceType
		wantErr bool
	}{
		{"skill", TypeSkill, false},
		{"agent", TypeAgent, false},
		{"command", TypeCommand, false},
		{"rule", TypeRule, false},
		{"workflow", TypeWorkflow, false},
		{"skills", TypeSkill, false},
		{"agents", TypeAgent, false},
		{"commands", TypeCommand, false},
		{"rules", TypeRule, false},
		{"workflows", TypeWorkflow, false},
		{"", "", true},
		{"plugin", "", true},
		{"Skill", "", true},
		{"skills ", "", true},
	}
	for _, tt := range tests {
		got, err := ParseResourceType(tt.in)
		if tt.wantErr {
			if !errors.Is(err, ErrInvalidResourceType) {
				t.Errorf("ParseResourceType(%q) err = %v, want ErrInvalidResourceType", tt.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseResourceType(%q) unexpected error: %v", tt.in, err)
			continue
		}
		if got != tt.want {
			t.Errorf("ParseResourceType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func fullManifestMore() Manifest {
	return Manifest{
		ID:          "demo",
		Name:        "Demo",
		Version:     "1.0.0",
		Type:        TypeSkill,
		Category:    "general",
		Description: "demo resource",
		Tags:        []string{"alpha", "beta"},
		Dependencies: []Dependency{
			{ID: "dep", Constraint: ">=1.0.0", Optional: true},
		},
		Compatibility: Compatibility{Harnesses: []HarnessCapability{
			{Name: "opencode", Strategy: StrategyNative, Features: []Feature{FeatureTools, FeatureModel}},
		}},
		Files:        []string{"SKILL.md"},
		Requirements: Requirements{Languages: []string{"go"}, Tools: []string{"git"}, Platforms: []string{"linux"}},
		Deprecated:   &Deprecation{Since: "1.0.0", Removal: "2.0.0", Replacement: "other"},
	}
}

func TestManifestCloneDeepCopyMore(t *testing.T) {
	orig := fullManifestMore()
	clone := orig.Clone()
	clone.Tags[0] = "changed"
	clone.Dependencies[0].ID = "changed"
	clone.Files[0] = "changed"
	clone.Compatibility.Harnesses[0].Name = "changed"
	clone.Compatibility.Harnesses[0].Features[0] = FeatureHooks
	clone.Requirements.Languages[0] = "changed"
	clone.Deprecated.Since = "changed"

	if orig.Tags[0] != "alpha" {
		t.Errorf("Tags mutated: %v", orig.Tags)
	}
	if orig.Dependencies[0].ID != "dep" {
		t.Errorf("Dependencies mutated: %v", orig.Dependencies)
	}
	if orig.Files[0] != "SKILL.md" {
		t.Errorf("Files mutated: %v", orig.Files)
	}
	if orig.Compatibility.Harnesses[0].Name != "opencode" || orig.Compatibility.Harnesses[0].Features[0] != FeatureTools {
		t.Errorf("Compatibility mutated: %+v", orig.Compatibility)
	}
	if orig.Requirements.Languages[0] != "go" {
		t.Errorf("Requirements mutated: %+v", orig.Requirements)
	}
	if orig.Deprecated.Since != "1.0.0" {
		t.Errorf("Deprecated mutated: %+v", orig.Deprecated)
	}
}

func TestManifestCloneNilDeprecatedMore(t *testing.T) {
	m := Manifest{ID: "plain"}
	clone := m.Clone()
	if clone.Deprecated != nil {
		t.Fatalf("Deprecated = %+v, want nil", clone.Deprecated)
	}
}

func TestCompatibilityCloneMore(t *testing.T) {
	orig := Compatibility{Harnesses: []HarnessCapability{
		{Name: "opencode", Strategy: StrategyNative, Features: []Feature{FeatureTools}},
	}}
	clone := orig.Clone()
	clone.Harnesses[0].Name = "changed"
	clone.Harnesses[0].Features[0] = FeatureHooks
	if orig.Harnesses[0].Name != "opencode" || orig.Harnesses[0].Features[0] != FeatureTools {
		t.Fatalf("original mutated: %+v", orig)
	}
}

func TestRequirementsCloneMore(t *testing.T) {
	orig := Requirements{Languages: []string{"go"}, Tools: []string{"git"}, Platforms: []string{"linux"}}
	clone := orig.Clone()
	clone.Languages[0] = "rust"
	clone.Tools[0] = "make"
	clone.Platforms[0] = "darwin"
	if orig.Languages[0] != "go" || orig.Tools[0] != "git" || orig.Platforms[0] != "linux" {
		t.Fatalf("original mutated: %+v", orig)
	}
}

func TestResourceCloneDeepCopyMore(t *testing.T) {
	orig := Resource{
		Manifest: fullManifestMore(),
		Content:  Content{Body: "body", Files: map[string][]byte{"a.md": []byte("abc")}},
		Origin:   Origin{Catalog: "cat", Path: "path", Checksum: "sum"},
	}
	clone := orig.Clone()
	clone.Manifest.Tags[0] = "changed"
	clone.Content.Files["a.md"][0] = 'z'
	clone.Content.Files["b.md"] = []byte("new")

	if orig.Manifest.Tags[0] != "alpha" {
		t.Errorf("manifest mutated: %v", orig.Manifest.Tags)
	}
	if string(orig.Content.Files["a.md"]) != "abc" {
		t.Errorf("file bytes mutated: %q", orig.Content.Files["a.md"])
	}
	if _, ok := orig.Content.Files["b.md"]; ok {
		t.Error("files map shared between clone and original")
	}
	if clone.Origin != orig.Origin {
		t.Errorf("Origin = %+v, want %+v", clone.Origin, orig.Origin)
	}
}

func TestSupportStrategyValidMore(t *testing.T) {
	for _, s := range []SupportStrategy{StrategyNative, StrategyDegraded, StrategyUnsupported} {
		if !s.Valid() {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range []SupportStrategy{"", "partial", "Native"} {
		if s.Valid() {
			t.Errorf("%q should be invalid", s)
		}
	}
}

func TestFeatureValidMore(t *testing.T) {
	for _, f := range []Feature{FeatureFrontmatter, FeatureTools, FeatureModel, FeaturePermissions, FeatureHooks} {
		if !f.Valid() {
			t.Errorf("%q should be valid", f)
		}
	}
	for _, f := range []Feature{"", "streaming", "Tools"} {
		if f.Valid() {
			t.Errorf("%q should be invalid", f)
		}
	}
}

func TestConflictPolicyValidMore(t *testing.T) {
	for _, p := range []ConflictPolicy{ConflictFail, ConflictSkip, ConflictBackup, ConflictForce} {
		if !p.Valid() {
			t.Errorf("%q should be valid", p)
		}
	}
	for _, p := range []ConflictPolicy{"", "overwrite", "Fail"} {
		if p.Valid() {
			t.Errorf("%q should be invalid", p)
		}
	}
}

func TestCapabilitiesSupportsMore(t *testing.T) {
	c := Capabilities{
		Types:    []ResourceType{TypeSkill, TypeAgent},
		Features: []Feature{FeatureTools, FeatureHooks},
	}
	if !c.Supports(TypeSkill) || !c.Supports(TypeAgent) {
		t.Errorf("expected supported types in %+v", c.Types)
	}
	if c.Supports(TypeRule) {
		t.Errorf("TypeRule unexpectedly supported")
	}
	if !c.SupportsFeature(FeatureTools) || !c.SupportsFeature(FeatureHooks) {
		t.Errorf("expected supported features in %+v", c.Features)
	}
	if c.SupportsFeature(FeatureModel) {
		t.Errorf("FeatureModel unexpectedly supported")
	}

	var empty Capabilities
	if empty.Supports(TypeSkill) {
		t.Error("empty capabilities should support no type")
	}
	if empty.SupportsFeature(FeatureTools) {
		t.Error("empty capabilities should support no feature")
	}
}

func TestSentinelErrorsExistMore(t *testing.T) {
	all := []error{
		ErrNotFound,
		ErrInvalidResourceType,
		ErrInvalidManifest,
		ErrCycle,
		ErrVersionConflict,
		ErrManagedFileModified,
		ErrUnmanagedCollision,
		ErrUnsupportedFeature,
		ErrPathTraversal,
		ErrConflict,
	}
	seen := map[string]bool{}
	for i, err := range all {
		if err == nil {
			t.Fatalf("sentinel %d is nil", i)
		}
		if err.Error() == "" {
			t.Fatalf("sentinel %d has empty message", i)
		}
		if seen[err.Error()] {
			t.Fatalf("duplicate sentinel message %q", err.Error())
		}
		seen[err.Error()] = true
	}
}

func TestProjectConfigCloneMore(t *testing.T) {
	orig := ProjectConfig{
		Version:   1,
		Project:   "demo",
		Resources: []SelectedResource{{ID: "a", Dependencies: []string{"b"}}},
		Harnesses: []string{"opencode"},
		Profiles:  []string{"default"},
		Catalogs:  []CatalogRef{{Name: "official", Path: "/tmp/cat"}},
		Conflict:  ConflictFail,
	}
	clone := orig.Clone()
	clone.Resources[0].ID = "changed"
	clone.Harnesses[0] = "changed"
	clone.Profiles[0] = "changed"
	clone.Catalogs[0].Name = "changed"
	if orig.Resources[0].ID != "a" || orig.Harnesses[0] != "opencode" || orig.Profiles[0] != "default" || orig.Catalogs[0].Name != "official" {
		t.Fatalf("original mutated: %+v", orig)
	}
	if clone.Project != orig.Project || clone.Conflict != orig.Conflict {
		t.Fatalf("scalar fields not copied: %+v", clone)
	}
}

func TestLayoutHelpers(t *testing.T) {
	l := Layout{
		Instructions: []string{"AGENTS.md"},
		Placements: []Placement{
			{Type: TypeSkill, Form: FormDir, Strategy: StrategyNative},
			{Type: TypeRule, Form: FormUnsupported, Strategy: StrategyUnsupported},
		},
	}
	if p, ok := l.For(TypeSkill); !ok || p.Form != FormDir {
		t.Fatalf("For(skill) = %+v, %v", p, ok)
	}
	if _, ok := l.For(TypeAgent); ok {
		t.Fatal("For(agent) should miss")
	}
	if !l.Supports(TypeSkill) || l.Supports(TypeRule) || l.Supports(TypeAgent) {
		t.Fatalf("Supports is wrong: %+v", l.Placements)
	}
	if !l.ReadsInstructions() || (Layout{}).ReadsInstructions() {
		t.Fatal("ReadsInstructions is wrong")
	}
}
