package domain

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

type Compatibility struct {
	Harnesses []HarnessCapability `yaml:"harnesses" json:"harnesses"`
}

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

type Requirements struct {
	Languages []string `yaml:"languages,omitempty" json:"languages,omitempty"`
	Tools     []string `yaml:"tools,omitempty" json:"tools,omitempty"`
	Platforms []string `yaml:"platforms,omitempty" json:"platforms,omitempty"`
}

func (r Requirements) Clone() Requirements {
	return Requirements{
		Languages: append([]string(nil), r.Languages...),
		Tools:     append([]string(nil), r.Tools...),
		Platforms: append([]string(nil), r.Platforms...),
	}
}

type Deprecation struct {
	Since       string `yaml:"since" json:"since"`
	Removal     string `yaml:"removal,omitempty" json:"removal,omitempty"`
	Replacement string `yaml:"replacement,omitempty" json:"replacement,omitempty"`
}
