package domain

import "context"

// Installer applies an install plan to a project directory.
type Installer interface {
	Apply(ctx context.Context, plan InstallPlan, cfg ProjectConfig) (ApplyResult, error)
	Preview(ctx context.Context, plan InstallPlan) (string, error)
}

// ApplyResult reports what was installed and what was left untouched.
type ApplyResult struct {
	Installed []InstalledEntry
	Conflicts []Conflict
	Unmanaged []string
	// Changed counts resources whose managed files were written or removed,
	// or whose pinned version changed, during this apply.
	Changed int
	// Rendered counts harness projection files whose content changed.
	Rendered int
}

// InstalledEntry records an installed resource and its exact state.
type InstalledEntry struct {
	ID       string   `yaml:"id" json:"id"`
	Version  string   `yaml:"version" json:"version"`
	Checksum string   `yaml:"checksum" json:"checksum"`
	Catalog  string   `yaml:"catalog" json:"catalog"`
	Files    []string `yaml:"files" json:"files"`
	Direct   bool     `yaml:"direct" json:"direct"`
	// Local marks resources installed from a project-local source (fetch
	// --to project) rather than the shared catalog.
	Local bool `yaml:"local,omitempty" json:"local,omitempty"`
}

// Conflict describes a path that could not be safely written or removed.
type Conflict struct {
	Path       string
	Kind       ConflictKind
	Resolution string
}

// ConflictKind classifies a safety conflict.
type ConflictKind string

const (
	ConflictModified        ConflictKind = "modified"
	ConflictUnmanaged       ConflictKind = "unmanaged"
	ConflictMissingChecksum ConflictKind = "missing-checksum"
)

// ConflictPolicy controls how the installer handles conflicts.
type ConflictPolicy string

const (
	ConflictFail   ConflictPolicy = "fail"
	ConflictSkip   ConflictPolicy = "skip"
	ConflictBackup ConflictPolicy = "backup"
	ConflictForce  ConflictPolicy = "force"
)

func (p ConflictPolicy) Valid() bool {
	switch p {
	case ConflictFail, ConflictSkip, ConflictBackup, ConflictForce:
		return true
	default:
		return false
	}
}
