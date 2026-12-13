// Package cli exposes the bagent command line interface. Command functions
// are pure with respect to the domain layer: they only orchestrate app components.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/config"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/spf13/cobra"
)

const (
	AppName   = "bagent"
	Version   = "0.1.0"
	Alias     = "bgt"
	agentsDir = ".agents"
)

type appKey struct{}

// NewRootCommand builds the CLI tree. Adapters are injected by the binary.
// Completion-command customization happens in RunWithInput, after the output
// writer is attached.
func NewRootCommand(adapters ...domain.Adapter) *cobra.Command {
	root := &cobra.Command{
		Use:           AppName,
		Short:         "Universal Agent Toolkit: manage reusable coding-agent capabilities",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// config commands manage config itself and must not depend on catalog resolution.
			if isConfigCommand(cmd) {
				return nil
			}
			// Set up structured logging before anything else so every subsequent
			// operation can be logged with context.
			debug, _ := cmd.Flags().GetBool("debug")
			level := logging.LevelWarn
			if debug {
				level = logging.LevelDebug
			}
			l := logging.NewText(cmd.ErrOrStderr(), level)
			dir, _ := cmd.Flags().GetString("dir")
			if dir == "" {
				dir = "."
			}
			cfgPath, _ := cmd.Flags().GetString("config")
			if cfgPath == "" {
				cfgPath = config.Path()
			}
			userCfg, err := config.LoadPath(cfgPath)
			if err != nil {
				return err
			}
			cat, _ := cmd.Flags().GetString("catalog")
			resolvedCat, err := resolveCatalog(dir, cat, userCfg, catalogMayBeCreated(cmd))
			if err != nil {
				return err
			}
			c, err := projectCatalog(cmd, dir, resolvedCat)
			if err != nil {
				return err
			}
			a, err := app.NewWithCatalog(dir, c, adapters...)
			if err != nil {
				return err
			}
			a.CatalogDir = resolvedCat
			a.AgentsOnly = userCfg.Install.AgentsOnly
			a.Installer.SetAgentsOnly(a.AgentsOnly)
			a.SetLogger(l)
			cmd.SetContext(logging.WithContext(context.WithValue(cmd.Context(), appKey{}, a), l))
			return nil
		},
	}
	root.PersistentFlags().String("dir", ".", "project root directory (defaults to current directory)")
	root.PersistentFlags().String("catalog", "", "catalog source path or configured name (default: config catalog, then <dir>/catalog)")
	root.PersistentFlags().String("config", "", "config file path (default: $BAGENT_CONFIG or user config dir)")
	root.PersistentFlags().String("profiles-dir", "", "profiles directory (default: <catalog>/profiles)")
	root.PersistentFlags().Bool("json", false, "emit machine-readable JSON where supported")
	root.PersistentFlags().Bool("debug", false, "emit structured debug logs to stderr")
	root.AddCommand(
		newInitCommand(), newBrowseCommand(), newSearchCommand(), newAddCommand(),
		newRemoveCommand(), newListCommand(), newUpdateCommand(), newSyncCommand(),
		newDoctorCommand(), newProfileCommand(), newExportCommand(), newImportCommand(),
		newFetchCommand(), newSeedCommand(), newValidateCommand(), newConfigCommand(),
	)
	return root
}

// Run executes the CLI with explicit output streams.
func Run(args []string, stdout, stderr io.Writer, adapters ...domain.Adapter) error {
	return RunWithInput(os.Stdin, args, stdout, stderr, adapters...)
}

// RunWithInput executes the CLI with an explicit stdin, used by the
// interactive selection flow and its tests.
func RunWithInput(stdin io.Reader, args []string, stdout, stderr io.Writer, adapters ...domain.Adapter) error {
	cmd := NewRootCommand(adapters...)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	configureCompletion(cmd)
	cmd.SetArgs(args)
	return cmd.Execute()
}

// projectCatalog layers the project's own resources over the resolved
// catalog, so resources fetched with `fetch --to project` keep resolving for
// list, sync, update and doctor. Fetched resources live beside their installed
// copies in .agents/<plural>/<id> with a manifest.yaml; a legacy
// .agents/fetched catalog is still read for older projects.
func projectCatalog(cmd *cobra.Command, projectDir, catalogDir string) (domain.Catalog, error) {
	base, err := catalog.NewFS(catalogDir)
	if err != nil {
		return nil, err
	}
	agentsRoot := filepath.Join(projectDir, agentsDir)
	info, err := os.Stat(agentsRoot)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return base, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: ignoring %s: not a directory\n", agentsRoot)
		return base, nil
	}
	legacy := filepath.Join(agentsRoot, "fetched")
	layers := []domain.Catalog{}
	// A broken project-local catalog must not take down every command; the
	// command that wrote it reports the real error.
	if projectCat, err := catalog.NewFSWithSkip(agentsRoot, func(p string) bool { return p == legacy }); err != nil {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: ignoring %s: %v\n", agentsRoot, err)
	} else {
		layers = append(layers, projectCat)
	}
	if info, err := os.Stat(legacy); err == nil && info.IsDir() {
		if extra, err := catalog.NewFS(legacy); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: ignoring %s: %v\n", legacy, err)
		} else {
			layers = append(layers, extra)
		}
	}
	layers = append(layers, base)
	return catalog.NewMulti("project", layers...), nil
}

// configureCompletion makes an unknown shell a real error instead of help
// with exit 0. It must run after the command's output writer is set, because
// cobra captures that writer when it builds the completion subcommands.
func configureCompletion(root *cobra.Command) {
	root.InitDefaultCompletionCmd()
	for _, c := range root.Commands() {
		if c.Name() != "completion" {
			continue
		}
		c.Args = cobra.MaximumNArgs(1)
		runE := c.RunE
		c.RunE = func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				if args[0] == "help" {
					return cmd.Help()
				}
				return fmt.Errorf("unknown shell %q: use bash, zsh, fish or powershell", args[0])
			}
			if runE != nil {
				return runE(cmd, args)
			}
			return cmd.Help()
		}
		return
	}
}

func currentApp(cmd *cobra.Command) (*app.App, error) {
	a, ok := cmd.Context().Value(appKey{}).(*app.App)
	if !ok {
		return nil, fmt.Errorf("application is not initialized")
	}
	return a, nil
}

func loadConfig(a *app.App) (domain.ProjectConfig, error) {
	path := filepath.Join(a.Root, agentsDir, manifest.ConfigFile)
	cfg, err := manifest.LoadProject(path)
	// LoadProject wraps the read error, so unwrap before checking existence.
	if errors.Is(err, os.ErrNotExist) {
		return domain.ProjectConfig{Version: 1, Conflict: domain.ConflictFail, Harnesses: []string{defaultHarness(a)}}, nil
	}
	if err != nil {
		return cfg, err
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.Conflict == "" {
		cfg.Conflict = domain.ConflictFail
	}
	return cfg, nil
}

func loadInstalled(a *app.App) ([]domain.InstalledEntry, error) {
	return manifest.LoadInstalled(filepath.Join(a.Root, agentsDir, manifest.InstalledFile))
}

// resolveCatalog picks the catalog source. Precedence:
//  1. --catalog flag (explicit path)
//  2. BAGENT_CATALOG env / config.catalog
//  3. <dir>/catalog (project-local default)
func resolveCatalog(projectDir, flag string, cfg config.Config, mayCreate bool) (string, error) {
	flag = strings.TrimSpace(flag)
	if flag != "" {
		path := config.ExpandHome(flag)
		if !mayCreate {
			if err := requireCatalogDir(path); err != nil {
				return "", err
			}
		}
		return path, nil
	}
	if p, ok, err := cfg.ResolveCatalogPath(); err != nil {
		return "", err
	} else if ok {
		if !mayCreate {
			if err := requireCatalogDir(p); err != nil {
				return "", err
			}
		}
		return p, nil
	}
	return filepath.Join(projectDir, "catalog"), nil
}

// catalogMayBeCreated reports whether the command writes into the catalog
// and may therefore create its directory.
func catalogMayBeCreated(cmd *cobra.Command) bool {
	switch cmd.Name() {
	case "fetch", "seed", "import":
		return true
	}
	return false
}

// requireCatalogDir rejects an explicitly configured catalog path that does
// not exist, instead of silently treating it as an empty catalog. The implicit
// <project>/catalog default is allowed to be absent.
func requireCatalogDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("catalog path %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("catalog path %s is not a directory", path)
	}
	return nil
}

// resolveProfilesDir returns the directory of profile YAML files. An explicit
// --profiles-dir wins; otherwise profiles live under the catalog root.
func resolveProfilesDir(cmd *cobra.Command, catalogDir string) (string, bool) {
	f := cmd.Flags().Lookup("profiles-dir")
	if f != nil && f.Changed {
		return config.ExpandHome(strings.TrimSpace(stringFlag(cmd, "profiles-dir"))), true
	}
	return filepath.Join(catalogDir, "profiles"), false
}

func isConfigCommand(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "config" {
			return true
		}
	}
	return false
}

func selectedIDs(cfg domain.ProjectConfig) []string {
	out := make([]string, 0, len(cfg.Resources))
	for _, sel := range cfg.Resources {
		out = append(out, sel.ID)
	}
	return out
}

func out(cmd *cobra.Command, format string, args ...interface{}) {
	fmt.Fprintf(cmd.OutOrStdout(), format, args...)
}

func printJSON(cmd *cobra.Command, value interface{}) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func planText(cmd *cobra.Command, a *app.App, plan domain.InstallPlan) error {
	text, err := a.Installer.Preview(cmd.Context(), plan)
	if err != nil {
		return err
	}
	out(cmd, "%s", text)
	return nil
}

func boolFlag(cmd *cobra.Command, name string) bool {
	v, _ := cmd.Flags().GetBool(name)
	return v
}

func stringSliceFlag(cmd *cobra.Command, name string) []string {
	v, _ := cmd.Flags().GetStringSlice(name)
	return v
}

func stringFlag(cmd *cobra.Command, name string) string {
	v, _ := cmd.Flags().GetString(name)
	return v
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
