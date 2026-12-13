package domain

type ResourceType string

const (
	TypeSkill      ResourceType = "skill"
	TypeAgent      ResourceType = "agent"
	TypeCommand    ResourceType = "command"
	TypeRule       ResourceType = "rule"
	TypeWorkflow   ResourceType = "workflow"
	TypeAutomation ResourceType = "automation"
)

func (t ResourceType) Valid() bool {
	switch t {
	case TypeSkill, TypeAgent, TypeCommand, TypeRule, TypeWorkflow, TypeAutomation:
		return true
	default:
		return false
	}
}

func (t ResourceType) Plural() string {
	return string(t) + "s"
}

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

type Origin struct {
	Catalog  string `yaml:"catalog" json:"catalog"`
	Path     string `yaml:"path" json:"path"`
	URL      string `yaml:"url,omitempty" json:"url,omitempty"`
	Revision string `yaml:"revision,omitempty" json:"revision,omitempty"`
	Checksum string `yaml:"checksum" json:"checksum"`
}

func (r Resource) Clone() Resource {
	out := r
	out.Manifest = r.Manifest.Clone()
	out.Content.Files = make(map[string][]byte, len(r.Content.Files))
	for k, v := range r.Content.Files {
		out.Content.Files[k] = append([]byte(nil), v...)
	}
	return out
}
