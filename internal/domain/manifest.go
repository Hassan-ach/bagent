package domain

// Manifest is the standardized metadata document for every resource.
type Manifest struct {
	ID            string        `yaml:"id" json:"id"`
	Name          string        `yaml:"name" json:"name"`
	Version       string        `yaml:"version" json:"version"`
	Type          ResourceType  `yaml:"type" json:"type"`
	Category      string        `yaml:"category" json:"category"`
	Description   string        `yaml:"description" json:"description"`
	Tags          []string      `yaml:"tags,omitempty" json:"tags,omitempty"`
	Dependencies  []Dependency  `yaml:"dependencies,omitempty" json:"dependencies,omitempty"`
	Compatibility Compatibility `yaml:"compatibility" json:"compatibility"`
	Files         []string      `yaml:"files,omitempty" json:"files,omitempty"`
	Requirements  Requirements  `yaml:"requirements,omitempty" json:"requirements,omitempty"`
	Deprecated    *Deprecation  `yaml:"deprecated,omitempty" json:"deprecated,omitempty"`
}

// Clone returns a deep copy of m.
func (m Manifest) Clone() Manifest {
	out := m
	out.Tags = append([]string(nil), m.Tags...)
	out.Dependencies = append([]Dependency(nil), m.Dependencies...)
	out.Files = append([]string(nil), m.Files...)
	out.Compatibility = m.Compatibility.Clone()
	out.Requirements = m.Requirements.Clone()
	if m.Deprecated != nil {
		d := *m.Deprecated
		out.Deprecated = &d
	}
	return out
}

// Compatibility declares how a resource behaves across harnesses.
type Compatibility struct {
	Harnesses []HarnessCapability `yaml:"harnesses" json:"harnesses"`
}

// Clone returns a deep copy of c.
func (c Compatibility) Clone() Compatibility {
	out := c
	out.Harnesses = append([]HarnessCapability(nil), c.Harnesses...)
	for i := range out.Harnesses {
		out.Harnesses[i].Features = append([]Feature(nil), c.Harnesses[i].Features...)
	}
	return out
}

// HarnessCapability declares support for one harness. Unsupported features
// are declared explicitly rather than silently dropped by an adapter.
type HarnessCapability struct {
	Name     string          `yaml:"name" json:"name"`
	Strategy SupportStrategy `yaml:"strategy" json:"strategy"`
	Features []Feature       `yaml:"features,omitempty" json:"features,omitempty"`
	Notes    string          `yaml:"notes,omitempty" json:"notes,omitempty"`
}

// SupportStrategy describes how faithfully a harness can render a resource.
type SupportStrategy string

const (
	StrategyNative      SupportStrategy = "native"
	StrategyDegraded    SupportStrategy = "degraded"
	StrategyUnsupported SupportStrategy = "unsupported"
)

func (s SupportStrategy) Valid() bool {
	switch s {
	case StrategyNative, StrategyDegraded, StrategyUnsupported:
		return true
	default:
		return false
	}
}

// Feature is a capability an adapter may or may not be able to render.
type Feature string

const (
	FeatureFrontmatter Feature = "frontmatter"
	FeatureTools       Feature = "tools"
	FeatureModel       Feature = "model"
	FeaturePermissions Feature = "permissions"
	FeatureHooks       Feature = "hooks"
)

func (f Feature) Valid() bool {
	switch f {
	case FeatureFrontmatter, FeatureTools, FeatureModel, FeaturePermissions, FeatureHooks:
		return true
	default:
		return false
	}
}

// Requirements declares optional platform and tool requirements.
type Requirements struct {
	Languages []string `yaml:"languages,omitempty" json:"languages,omitempty"`
	Tools     []string `yaml:"tools,omitempty" json:"tools,omitempty"`
	Platforms []string `yaml:"platforms,omitempty" json:"platforms,omitempty"`
}

// Clone returns a deep copy of r.
func (r Requirements) Clone() Requirements {
	return Requirements{
		Languages: append([]string(nil), r.Languages...),
		Tools:     append([]string(nil), r.Tools...),
		Platforms: append([]string(nil), r.Platforms...),
	}
}

// Deprecation records the retirement timeline for a resource.
type Deprecation struct {
	Since       string `yaml:"since" json:"since"`
	Removal     string `yaml:"removal,omitempty" json:"removal,omitempty"`
	Replacement string `yaml:"replacement,omitempty" json:"replacement,omitempty"`
}
