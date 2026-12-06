package domain

// ProjectConfig is the desired state stored in .agents/config.yaml.
type ProjectConfig struct {
	Version    int                `yaml:"version" json:"version"`
	Project    string             `yaml:"project,omitempty" json:"project,omitempty"`
	Resources  []SelectedResource `yaml:"resources" json:"resources"`
	Harnesses  []string           `yaml:"harnesses" json:"harnesses"`
	Languages  []string           `yaml:"languages,omitempty" json:"languages,omitempty"`
	Strategies []string           `yaml:"strategies,omitempty" json:"strategies,omitempty"`
	Profiles   []string           `yaml:"profiles,omitempty" json:"profiles,omitempty"`
	Catalogs   []CatalogRef       `yaml:"catalogs,omitempty" json:"catalogs,omitempty"`
	Conflict   ConflictPolicy     `yaml:"conflict_policy,omitempty" json:"conflict_policy,omitempty"`
}

// Clone returns a deep copy of c.
func (c ProjectConfig) Clone() ProjectConfig {
	out := c
	out.Resources = append([]SelectedResource(nil), c.Resources...)
	out.Harnesses = append([]string(nil), c.Harnesses...)
	out.Languages = append([]string(nil), c.Languages...)
	out.Strategies = append([]string(nil), c.Strategies...)
	out.Profiles = append([]string(nil), c.Profiles...)
	out.Catalogs = append([]CatalogRef(nil), c.Catalogs...)
	return out
}

// SelectedResource records a resource selected for a project.
type SelectedResource struct {
	ID           string   `yaml:"id" json:"id"`
	Constraint   string   `yaml:"constraint,omitempty" json:"constraint,omitempty"`
	Catalog      string   `yaml:"catalog,omitempty" json:"catalog,omitempty"`
	Direct       bool     `yaml:"direct" json:"direct"`
	Dependencies []string `yaml:"dependencies,omitempty" json:"dependencies,omitempty"`
}

// CatalogRef references an additional catalog source.
type CatalogRef struct {
	Name string `yaml:"name" json:"name"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
}
