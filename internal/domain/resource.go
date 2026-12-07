// Package domain contains the canonical, harness-independent model of bagent.
// It intentionally performs no I/O and has no knowledge of any coding harness.
package domain

// ResourceType identifies the kind of a canonical resource.
type ResourceType string

const (
	TypeSkill      ResourceType = "skill"
	TypeAgent      ResourceType = "agent"
	TypeCommand    ResourceType = "command"
	TypeRule       ResourceType = "rule"
	TypeWorkflow   ResourceType = "workflow"
	TypeAutomation ResourceType = "automation"
)

// Valid reports whether t is a supported resource type.
func (t ResourceType) Valid() bool {
	switch t {
	case TypeSkill, TypeAgent, TypeCommand, TypeRule, TypeWorkflow, TypeAutomation:
		return true
	default:
		return false
	}
}

// Plural returns the directory name used for this resource type in a project.
func (t ResourceType) Plural() string {
	return string(t) + "s"
}

// ParseResourceType parses a singular or plural resource type name.
func ParseResourceType(s string) (ResourceType, error) {
	t := ResourceType(s)
	switch t {
	case TypeSkill, TypeAgent, TypeCommand, TypeRule, TypeWorkflow, TypeAutomation:
		return t, nil
	case "skills":
		return TypeSkill, nil
	case "agents":
		return TypeAgent, nil
	case "commands":
		return TypeCommand, nil
	case "rules":
		return TypeRule, nil
	case "workflows":
		return TypeWorkflow, nil
	case "automations":
		return TypeAutomation, nil
	default:
		return "", ErrInvalidResourceType
	}
}

// Resource is a canonical resource: metadata plus its harness-free content.
type Resource struct {
	Manifest Manifest
	Content  Content
	Origin   Origin
}

// Content holds the canonical Markdown body and supporting files.
// Files keys are relative paths and must be listed in Manifest.Files.
type Content struct {
	Body  string
	Files map[string][]byte
}

// Origin records where a resource was sourced from and its content checksum.
// URL and Revision are set for resources fetched from a remote source.
type Origin struct {
	Catalog  string `yaml:"catalog" json:"catalog"`
	Path     string `yaml:"path" json:"path"`
	URL      string `yaml:"url,omitempty" json:"url,omitempty"`
	Revision string `yaml:"revision,omitempty" json:"revision,omitempty"`
	Checksum string `yaml:"checksum" json:"checksum"`
}

// Clone returns a deep copy so callers cannot mutate shared state.
func (r Resource) Clone() Resource {
	out := r
	out.Manifest = r.Manifest.Clone()
	out.Content.Files = make(map[string][]byte, len(r.Content.Files))
	for k, v := range r.Content.Files {
		out.Content.Files[k] = append([]byte(nil), v...)
	}
	return out
}
