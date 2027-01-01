package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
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

type Kind string

const (
	KindLocal  Kind = "local"
	KindGitHub Kind = "github"
	KindGit    Kind = "git"
)

type CatalogSource struct {
	Name string `yaml:"name,omitempty" json:"name,omitempty"`
	Kind Kind   `yaml:"kind" json:"kind"`

	Path string `yaml:"path,omitempty" json:"path,omitempty"`

	Repo string `yaml:"repo,omitempty" json:"repo,omitempty"`
	Ref  string `yaml:"ref,omitempty" json:"ref,omitempty"`
	URL  string `yaml:"url,omitempty" json:"url,omitempty"`
}

type InstallConfig struct {
	AgentsOnly bool `yaml:"agents_only,omitempty" json:"agents_only,omitempty"`
}

type Config struct {
	Version int           `yaml:"version" json:"version"`
	Catalog CatalogSource `yaml:"catalog,omitempty" json:"catalog,omitempty"`
	Install InstallConfig `yaml:"install,omitempty" json:"install,omitempty"`
}

func Default() Config {
	return Config{Version: Version}
}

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

// DataDir is where bagent keeps shared data. install.sh and install.ps1 use the
// same place.
func DataDir() string {
	if dir := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(dir) {
		return filepath.Join(dir, "bagent")
	}
	if dir := os.Getenv("LOCALAPPDATA"); runtime.GOOS == "windows" && dir != "" {
		return filepath.Join(dir, "bagent")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "bagent")
}

// DefaultCatalogDir is the catalog used when none is configured and the project
// has none of its own.
func DefaultCatalogDir() string {
	return filepath.Join(DataDir(), "catalog")
}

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

		if strings.TrimSpace(c.Catalog.Repo) == "" && strings.TrimSpace(c.Catalog.URL) == "" {
			return domain.NewConfigMissing(fmt.Sprintf("catalog.repo or catalog.url for %s catalogs", c.Catalog.Kind))
		}
	default:
		return domain.NewConfigInvalid("catalog.kind", fmt.Sprintf("unsupported catalog kind %q", c.Catalog.Kind))
	}
	return nil
}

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

func IsHomePath(p string) bool {
	return p == "~" || strings.HasPrefix(p, "~/")
}
