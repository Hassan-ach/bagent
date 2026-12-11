// Package config loads and saves the bagent user configuration.
//
// The config is intentionally small: it selects a default catalog source.
// Catalog sources are abstract so future kinds (github/git/http) can be added
// without changing command code.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"gopkg.in/yaml.v3"
)

const (
	Version     = 1
	DefaultName = "config.yaml"
	envConfig   = "BAGENT_CONFIG"
	envCatalog  = "BAGENT_CATALOG"
)

// Kind identifies where a catalog comes from.
type Kind string

const (
	KindLocal  Kind = "local"
	KindGitHub Kind = "github" // reserved; not resolved yet
	KindGit    Kind = "git"    // reserved; not resolved yet
)

// CatalogSource describes a catalog location. Only KindLocal is resolved by the
// current CLI; other kinds are validated and reserved for future resolvers.
type CatalogSource struct {
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
	Kind Kind   `yaml:"kind" json:"kind"`
	// Local catalog root.
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
	// Remote catalog coordinates (future).
	Repo string `yaml:"repo,omitempty" json:"repo,omitempty"`
	Ref  string `yaml:"ref,omitempty" json:"ref,omitempty"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
}

// InstallConfig controls how project installs are rendered.
type InstallConfig struct {
	// AgentsOnly renders only the canonical .agents/ tree and AGENTS.md,
	// skipping harness projections such as .opencode/ or .claude/.
	AgentsOnly bool `yaml:"agents_only,omitempty" json:"agents_only,omitempty"`
}

// Config is the user-level bagent configuration.
type Config struct {
	Version int           `yaml:"version" json:"version"`
	Catalog CatalogSource `yaml:"catalog,omitempty" json:"catalog,omitempty"`
	Install InstallConfig `yaml:"install,omitempty" json:"install,omitempty"`
}

// Default returns an empty config (no default catalog configured).
func Default() Config {
	return Config{Version: Version}
}

// Path returns the config file path, honoring BAGENT_CONFIG.
func Path() string {
	if v := strings.TrimSpace(os.Getenv(envConfig)); v != "" {
		return v
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "bagent", DefaultName)
}

// LoadPath reads a config file. A missing file returns Default().
func LoadPath(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, domain.NewConfigInvalid("read", err.Error()).
			WithCause(err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, domain.NewConfigInvalid("parse", err.Error()).
			WithContext("path", path).
			WithCause(err)
	}
	if cfg.Version == 0 {
		cfg.Version = Version
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, domain.NewConfigInvalid("load", err.Error()).
			WithContext("path", path).
			WithCause(err)
	}
	return cfg, nil
}

// Save writes cfg to path.
func Save(path string, cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = Version
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return domain.NewConfigInvalid("marshal", err.Error()).
			WithCause(err)
	}
	return fsx.WriteFile(filepath.Dir(path), filepath.Base(path), data, 0o644)
}

// Validate checks that the config is usable.
func (c Config) Validate() error {
	if c.Catalog.Kind == "" && c.Catalog.Path == "" && c.Catalog.Repo == "" && c.Catalog.URL == "" {
		return nil
	}
	switch c.Catalog.Kind {
	case KindLocal, "":
		if strings.TrimSpace(c.Catalog.Path) == "" {
			return domain.NewConfigMissing("catalog.path")
		}
	case KindGitHub, KindGit:
		// reserved for future resolvers
		if strings.TrimSpace(c.Catalog.Repo) == "" && strings.TrimSpace(c.Catalog.URL) == "" {
			return domain.NewConfigMissing(fmt.Sprintf("catalog.repo or catalog.url for %s catalogs", c.Catalog.Kind))
		}
	default:
		return domain.NewConfigInvalid("catalog.kind", fmt.Sprintf("unsupported catalog kind %q", c.Catalog.Kind))
	}
	return nil
}

// ResolveCatalogPath returns the configured local catalog path.
// It returns ("", false, nil) when no catalog is configured.
// It returns an error for catalog kinds that are not locally resolvable yet.
func (c Config) ResolveCatalogPath() (string, bool, error) {
	if v := strings.TrimSpace(os.Getenv(envCatalog)); v != "" {
		return ExpandHome(v), true, nil
	}
	src := c.Catalog
	if src.Kind == "" && src.Path == "" && src.Repo == "" && src.URL == "" {
		return "", false, nil
	}
	kind := src.Kind
	if kind == "" {
		kind = KindLocal
	}
	switch kind {
	case KindLocal:
		p := strings.TrimSpace(src.Path)
		if p == "" {
			return "", false, domain.NewConfigMissing("catalog.path")
		}
		return ExpandHome(p), true, nil
	case KindGitHub, KindGit:
		return "", false, domain.NewConfigInvalid("catalog.kind",
			fmt.Sprintf("catalog kind %q is configured but not supported yet (repo=%s url=%s); use a local catalog path for now", kind, src.Repo, src.URL))
	default:
		return "", false, domain.NewConfigInvalid("catalog.kind", fmt.Sprintf("unsupported catalog kind %q", kind))
	}
}

// ExpandHome expands a leading ~ or ~/ in a path.
func ExpandHome(p string) string {
	if !IsHomePath(p) {
		return p
	}
	home, _ := os.UserHomeDir()
	if p == "~" {
		return home
	}
	return filepath.Join(home, p[2:])
}

// IsHomePath reports whether ExpandHome would expand p.
func IsHomePath(p string) bool {
	return p == "~" || strings.HasPrefix(p, "~/")
}
