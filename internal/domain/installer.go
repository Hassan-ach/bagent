package domain

import "context"

type Installer interface {
	Apply(ctx context.Context, plan InstallPlan, cfg ProjectConfig) (ApplyResult, error)
	Preview(ctx context.Context, plan InstallPlan) (string, error)
}

type ApplyResult struct {
	Installed []InstalledEntry
	Conflicts []Conflict
	Unmanaged []string

	Changed int

	Rendered int
}

type InstalledEntry struct {
	ID       string   `yaml:"id" json:"id"`
	Version  string   `yaml:"version" json:"version"`
	Checksum string   `yaml:"checksum" json:"checksum"`
	Catalog  string   `yaml:"catalog" json:"catalog"`
	Files    []string `yaml:"files" json:"files"`
	Direct   bool     `yaml:"direct" json:"direct"`

	Local bool `yaml:"local,omitempty" json:"local,omitempty"`
}

type Conflict struct {
	Path       string
	Kind       ConflictKind
	Resolution string
}

type ConflictKind string

const (
	ConflictModified        ConflictKind = "modified"
	ConflictUnmanaged       ConflictKind = "unmanaged"
	ConflictMissingChecksum ConflictKind = "missing-checksum"
)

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
