// Package manifest reads and writes canonical resource manifests, project
// configuration, install records and lockfiles.
package manifest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/Hassan-ach/bagent/internal/hash"
	"gopkg.in/yaml.v3"
)

const (
	ManifestFile  = "manifest.yaml"
	SourceFile    = "source.yaml"
	ConfigFile    = "config.yaml"
	InstalledFile = "manifest.json"
	LockFile      = "bagent.lock.json"
)

type sourceDoc struct {
	Catalog  string `yaml:"catalog"`
	Path     string `yaml:"path,omitempty"`
	URL      string `yaml:"url,omitempty"`
	Revision string `yaml:"revision,omitempty"`
}

// LoadSource reads the provenance recorded next to an imported resource.
// A missing source.yaml yields an empty ref.
func LoadSource(dir string) (domain.SourceRef, error) {
	var src sourceDoc
	data, err := os.ReadFile(filepath.Join(dir, SourceFile))
	if err != nil {
		if os.IsNotExist(err) {
			return domain.SourceRef{}, nil
		}
		return domain.SourceRef{}, err
	}
	if err := yaml.Unmarshal(data, &src); err != nil {
		return domain.SourceRef{}, fmt.Errorf("parse %s: %w", SourceFile, err)
	}
	return domain.SourceRef{Catalog: src.Catalog, Path: src.Path, URL: src.URL, Revision: src.Revision}, nil
}

// LoadResource loads one canonical resource from dir.
func LoadResource(dir string) (domain.Resource, error) {
	var r domain.Resource
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return r, fmt.Errorf("read %s: %w", ManifestFile, err)
	}
	if err := yaml.Unmarshal(data, &r.Manifest); err != nil {
		return r, fmt.Errorf("parse %s: %w", ManifestFile, err)
	}
	r.Content.Files = make(map[string][]byte, len(r.Manifest.Files))
	primary := ""
	for _, name := range r.Manifest.Files {
		body, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return r, fmt.Errorf("read resource file %s: %w", name, err)
		}
		r.Content.Files[name] = body
		if primary == "" || filepath.Base(name) == "SKILL.md" {
			primary = name
		}
	}
	if primary != "" {
		r.Content.Body = string(r.Content.Files[primary])
	}
	r.Origin = domain.Origin{Path: dir, Catalog: "official"}
	if src, err := os.ReadFile(filepath.Join(dir, SourceFile)); err == nil {
		var doc sourceDoc
		if err := yaml.Unmarshal(src, &doc); err == nil {
			r.Origin.Catalog = doc.Catalog
			r.Origin.Path = doc.Path
			r.Origin.URL = doc.URL
			r.Origin.Revision = doc.Revision
		}
	}
	sum, err := hash.Dir(dir)
	if err != nil {
		return r, fmt.Errorf("hash resource %s: %w", r.Manifest.ID, err)
	}
	r.Origin.Checksum = sum
	return r, nil
}

// SaveResource writes a canonical resource into dir.
// LoadManifest reads only manifest.yaml, without loading payload files. It is
// used when the payload may already have been removed (for example while
// cleaning up a removed project-local resource).
func LoadManifest(dir string) (domain.Manifest, error) {
	var m domain.Manifest
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return m, fmt.Errorf("read %s: %w", ManifestFile, err)
	}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return m, fmt.Errorf("parse %s: %w", ManifestFile, err)
	}
	return m, nil
}

func SaveResource(dir string, r domain.Resource) error {
	data, err := yaml.Marshal(r.Manifest)
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}
	if err := fsx.WriteFile(dir, ManifestFile, data, 0o644); err != nil {
		return err
	}
	for _, name := range sortedKeys(r.Content.Files) {
		if err := fsx.WriteFile(dir, name, r.Content.Files[name], 0o644); err != nil {
			return err
		}
	}
	if r.Origin.Catalog != "" {
		src, err := yaml.Marshal(sourceDoc{Catalog: r.Origin.Catalog, Path: r.Origin.Path, URL: r.Origin.URL, Revision: r.Origin.Revision})
		if err != nil {
			return err
		}
		if err := fsx.WriteFile(dir, SourceFile, src, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(m map[string][]byte) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// LoadProject reads .agents/config.yaml.
func LoadProject(path string) (domain.ProjectConfig, error) {
	var c domain.ProjectConfig
	data, err := os.ReadFile(path)
	if err != nil {
		return c, fmt.Errorf("read project config: %w", err)
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("parse project config: %w", err)
	}
	return c, nil
}

// SaveProject writes .agents/config.yaml.
func SaveProject(path string, c domain.ProjectConfig) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return fsx.WriteFile(filepath.Dir(path), filepath.Base(path), data, 0o644)
}

// LoadLockfile reads a lockfile. A missing lockfile returns an empty one.
func LoadLockfile(path string) (domain.Lockfile, error) {
	var l domain.Lockfile
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{}}, nil
	}
	if err != nil {
		return l, fmt.Errorf("read lockfile: %w", err)
	}
	if err := json.Unmarshal(data, &l); err != nil {
		return l, fmt.Errorf("parse lockfile: %w", err)
	}
	if l.Resources == nil {
		l.Resources = map[string]domain.LockedResource{}
	}
	return l, nil
}

// SaveLockfile writes a lockfile atomically.
func SaveLockfile(path string, l domain.Lockfile) error {
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteFile(filepath.Dir(path), filepath.Base(path), append(data, '\n'), 0o644)
}

// LoadInstalled reads .agents/manifest.json. A missing file returns empty.
func LoadInstalled(path string) ([]domain.InstalledEntry, error) {
	var entries []domain.InstalledEntry
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read installed manifest: %w", err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse installed manifest: %w", err)
	}
	return entries, nil
}

// SaveInstalled writes .agents/manifest.json.
func SaveInstalled(path string, entries []domain.InstalledEntry) error {
	if entries == nil {
		entries = []domain.InstalledEntry{}
	}
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteFile(filepath.Dir(path), filepath.Base(path), append(data, '\n'), 0o644)
}
