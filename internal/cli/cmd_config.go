package cli

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/config"
	"github.com/spf13/cobra"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show or update bagent configuration",
	}
	cmd.AddCommand(newConfigShowCommand())
	cmd.AddCommand(newConfigSetCatalogCommand())
	cmd.AddCommand(newConfigSetAgentsOnlyCommand())
	return cmd
}

func newConfigShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the effective configuration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfgPath := configPathFlag(cmd)
			cfg, err := config.LoadPath(cfgPath)
			if err != nil {
				return err
			}
			resolved, hasResolved, resolveErr := cfg.ResolveCatalogPath()
			if boolFlag(cmd, "json") {
				return printJSON(cmd, map[string]interface{}{
					"path":             cfgPath,
					"version":          cfg.Version,
					"catalog":          cfg.Catalog,
					"catalog_resolved": resolved,
					"catalog_error":    errString(resolveErr),
					"catalog_set":      hasResolved,
					"agents_only":      cfg.Install.AgentsOnly,
				})
			}
			out(cmd, "config: %s\n", cfgPath)
			out(cmd, "install.agents_only: %t\n", cfg.Install.AgentsOnly)
			if cfg.Catalog.Kind == "" && cfg.Catalog.Path == "" && cfg.Catalog.Repo == "" && cfg.Catalog.URL == "" {
				out(cmd, "catalog: (not set; defaults to <dir>/catalog)\n")
			} else {
				out(cmd, "catalog.kind: %s\n", cfg.Catalog.Kind)
				if cfg.Catalog.Path != "" {
					out(cmd, "catalog.path: %s\n", cfg.Catalog.Path)
				}
				if cfg.Catalog.Repo != "" {
					out(cmd, "catalog.repo: %s\n", cfg.Catalog.Repo)
				}
				if cfg.Catalog.Ref != "" {
					out(cmd, "catalog.ref: %s\n", cfg.Catalog.Ref)
				}
				if cfg.Catalog.URL != "" {
					out(cmd, "catalog.url: %s\n", cfg.Catalog.URL)
				}
				if resolveErr != nil {
					out(cmd, "catalog.resolved: error: %v\n", resolveErr)
				} else if hasResolved {
					out(cmd, "catalog.resolved: %s\n", resolved)
				}
			}
			return nil
		},
	}
}

func newConfigSetCatalogCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set-catalog <path-or-source>",
		Short: "Set the default catalog source (local path, or github:owner/repo[@ref])",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath := configPathFlag(cmd)
			cfg, err := config.LoadPath(cfgPath)
			if err != nil {
				return err
			}
			src, err := parseCatalogSource(args[0])
			if err != nil {
				return err
			}
			if src.Kind == config.KindLocal {
				if err := requireCatalogDir(config.ExpandHome(src.Path)); err != nil {
					return err
				}
				// Relative paths resolve against the cwd, so store them
				// absolute; keep ~ for portability (it expands at use time).
				if !config.IsHomePath(src.Path) && !filepath.IsAbs(src.Path) {
					abs, err := filepath.Abs(src.Path)
					if err != nil {
						return err
					}
					src.Path = abs
				}
			}
			cfg.Version = config.Version
			cfg.Catalog = src
			if err := config.Save(cfgPath, cfg); err != nil {
				return err
			}
			out(cmd, "Saved catalog config to %s\n", cfgPath)
			out(cmd, "  kind: %s\n", src.Kind)
			if src.Path != "" {
				out(cmd, "  path: %s\n", src.Path)
			}
			if src.Repo != "" {
				out(cmd, "  repo: %s\n", src.Repo)
			}
			if src.Ref != "" {
				out(cmd, "  ref: %s\n", src.Ref)
			}
			if src.Kind == config.KindGitHub || src.Kind == config.KindGit {
				out(cmd, "  note: %s catalogs are stored in config but not resolved yet; use a local path until cloud support lands.\n", src.Kind)
			}
			return nil
		},
	}
	return cmd
}

func newConfigSetAgentsOnlyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set-agents-only <true|false>",
		Short: "Render only .agents/ and AGENTS.md for project installs",
		Long: "When true, project-level installs write the canonical .agents/ tree and\n" +
			"regenerate AGENTS.md, skipping harness projections such as .opencode/\n" +
			"or .claude/. When false (the default) every configured harness adapter\n" +
			"is rendered too.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			value, err := strconv.ParseBool(strings.TrimSpace(args[0]))
			if err != nil {
				return fmt.Errorf("invalid value %q: use true or false", args[0])
			}
			cfgPath := configPathFlag(cmd)
			cfg, err := config.LoadPath(cfgPath)
			if err != nil {
				return err
			}
			cfg.Version = config.Version
			cfg.Install.AgentsOnly = value
			if err := config.Save(cfgPath, cfg); err != nil {
				return err
			}
			out(cmd, "Saved install.agents_only=%t to %s\n", value, cfgPath)
			return nil
		},
	}
}

func parseCatalogSource(raw string) (config.CatalogSource, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return config.CatalogSource{}, fmt.Errorf("catalog source is required")
	}
	if strings.HasPrefix(raw, "github:") {
		rest := strings.TrimPrefix(raw, "github:")
		repo, ref := splitRef(rest)
		if repo == "" {
			return config.CatalogSource{}, fmt.Errorf("github catalog source must be github:owner/repo[@ref]")
		}
		return config.CatalogSource{Kind: config.KindGitHub, Repo: repo, Ref: ref}, nil
	}
	if strings.HasPrefix(raw, "git:") {
		rest := strings.TrimPrefix(raw, "git:")
		url, ref := splitRef(rest)
		if url == "" {
			return config.CatalogSource{}, fmt.Errorf("git catalog source must be git:<url>[@ref]")
		}
		return config.CatalogSource{Kind: config.KindGit, URL: url, Ref: ref}, nil
	}
	// Default: local path.
	return config.CatalogSource{Kind: config.KindLocal, Path: raw}, nil
}

func splitRef(s string) (string, string) {
	i := strings.LastIndex(s, "@")
	if i <= 0 || i == len(s)-1 {
		return s, ""
	}
	return s[:i], s[i+1:]
}

func configPathFlag(cmd *cobra.Command) string {
	p, _ := cmd.Flags().GetString("config")
	if strings.TrimSpace(p) == "" {
		p = config.Path()
	}
	return p
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
