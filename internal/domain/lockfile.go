package domain

import "time"

// Lockfile is the reproducible source of truth for an installed project.
type Lockfile struct {
	Version     int                       `json:"version"`
	GeneratedAt time.Time                 `json:"generated_at"`
	Resources   map[string]LockedResource `json:"resources"`
}

// LockedResource records one exact, content-addressed resource version.
type LockedResource struct {
	ID       string       `json:"id"`
	Version  string       `json:"version"`
	Checksum string       `json:"checksum"`
	Source   SourceRef    `json:"source"`
	Depends  []string     `json:"depends_on"`
	Files    []LockedFile `json:"files"`
}

// SourceRef identifies where a locked resource came from.
type SourceRef struct {
	Catalog  string `json:"catalog"`
	Path     string `json:"path,omitempty"`
	URL      string `json:"url,omitempty"`
	Revision string `json:"revision,omitempty"`
}

// LockedFile records the hash of a single installed file.
type LockedFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
