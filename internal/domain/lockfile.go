package domain

import "time"

type Lockfile struct {
	Version     int                       `json:"version"`
	GeneratedAt time.Time                 `json:"generated_at"`
	Resources   map[string]LockedResource `json:"resources"`
}

type LockedResource struct {
	ID       string       `json:"id"`
	Version  string       `json:"version"`
	Checksum string       `json:"checksum"`
	Source   SourceRef    `json:"source"`
	Depends  []string     `json:"depends_on"`
	Files    []LockedFile `json:"files"`
}

type SourceRef struct {
	Catalog  string `json:"catalog"`
	Path     string `json:"path,omitempty"`
	URL      string `json:"url,omitempty"`
	Revision string `json:"revision,omitempty"`
}

type LockedFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
