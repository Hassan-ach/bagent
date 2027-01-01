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
	Alias     = "bgt"
	agentsDir = ".agents"
)

// Version is the CLI version. Release builds override it with
// -ldflags "-X github.com/Hassan-ach/bagent/internal/cli.Version=<tag>".
var Version = "0.1.0"

type appKey struct{}

func NewRootCommand(adapters ...domain.Adapter) *cobra.Command {
	root := &cobra.Command{
		Use:   AppName,
		Short: "Universal Agent Toolkit: manage reusable coding-agent capabilities",
		Long: "Universal Agent Toolkit: manage reusable coding-agent capabilities.\n\n" +
			"Run it without a command in a terminal to open the dashboard.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// config commands manage config itself and must not depend on catalog resolution.
			if isConfigCommand(cmd) {
				return nil
			}
			// Printing help must work even when the catalog does not resolve.
			if !cmd.HasParent() && !dashboardEnabled(cmd) {
				return nil
			}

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
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !dashboardEnabled(cmd) {
				return cmd.Help()
			}
			return runDashboard(cmd)
		},
	}
	root.Flags().Bool("no-tui", false, "print this help instead of opening the dashboard")
	root.PersistentFlags().String("dir", ".", "project root directory (defaults to current directory)")
	root.PersistentFlags().String("catalog", "", "catalog source path or configured name (default: config catalog, then <dir>/catalog, then the shared catalog)")
	root.PersistentFlags().String("config", "", "config file path (default: $BAGENT_CONFIG or user config dir)")
	root.PersistentFlags().String("profiles-dir", "", "profiles directory (default: <catalog>/profiles)")
	root.PersistentFlags().Bool("json", false, "emit machine-readable JSON where supported")
	root.PersistentFlags().Bool("debug", false, "emit structured debug logs to stderr")
	root.AddCommand(
		newInitCommand(), newBrowseCommand(), newSearchCommand(), newAddCommand(),
		newRemoveCommand(), newListCommand(), newUpdateCommand(), newSyncCommand(),
		newDoctorCommand(), newProfileCommand(), newExportCommand(), newImportCommand(),
		newFetchCommand(), newSeedCommand(), newValidateCommand(), newConfigCommand(),
		newSkillCommand(),
	)
	return root
}

func Run(args []string, stdout, stderr io.Writer, adapters ...domain.Adapter) error {
	return RunWithInput(os.Stdin, args, stdout, stderr, adapters...)
}

// Main runs the program and returns its exit code. Errors carry the name it
// was started with, because the alias is a link to the same binary.
func Main(adapters ...domain.Adapter) int {
	if err := Run(os.Args[1:], os.Stdout, os.Stderr, adapters...); err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", programName(os.Args[0]), err)
		return 1
	}
	return 0
}

func programName(arg0 string) string {
	if strings.TrimSuffix(filepath.Base(arg0), ".exe") == Alias {
		return Alias
	}
	return AppName
}

func RunWithInput(stdin io.Reader, args []string, stdout, stderr io.Writer, adapters ...domain.Adapter) error {
	cmd := NewRootCommand(adapters...)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	configureCompletion(cmd)
	cmd.SetArgs(args)
	return cmd.Execute()
}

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
	own := filepath.Join(projectDir, "catalog")
	if info, err := os.Stat(own); err == nil && info.IsDir() {
		return own, nil
	}
	return config.DefaultCatalogDir(), nil
}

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
