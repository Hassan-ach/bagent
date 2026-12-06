package domain

// Dependency is a declared relationship to another resource.
type Dependency struct {
	ID         string `yaml:"id" json:"id"`
	Constraint string `yaml:"version,omitempty" json:"version,omitempty"`
	Optional   bool   `yaml:"optional,omitempty" json:"optional,omitempty"`
}
