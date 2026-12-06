// Package cli exposes the bagent command line interface. Command functions
// are pure with respect to the domain layer: they only orchestrate app components.
package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/bagi/bagent/internal/app"
	"github.com/bagi/bagent/internal/domain"
	"github.com/bagi/bagent/internal/manifest"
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
func NewRootCommand(adapters ...domain.Adapter) *cobra.Command {
	root := &cobra.Command{
		Use:           AppName,
		Short:         "Universal Agent Toolkit: manage reusable coding-agent capabilities",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			dir, _ := cmd.Flags().GetString("dir")
			cat, _ := cmd.Flags().GetString("catalog")
			if dir == "" {
				dir = "."
			}
			if cat == "" {
				cat = filepath.Join(dir, "catalog")
			}
			a, err := app.New(dir, cat, adapters...)
			if err != nil {
				return err
			}
			cmd.SetContext(context.WithValue(cmd.Context(), appKey{}, a))
			return nil
		},
	}
	root.PersistentFlags().String("dir", ".", "project root directory")
	root.PersistentFlags().String("catalog", "", "catalog directory (defaults to <dir>/catalog)")
	root.PersistentFlags().String("profiles-dir", "profiles", "profiles directory")
	root.PersistentFlags().Bool("json", false, "emit machine-readable JSON where supported")
	root.AddCommand(
		newInitCommand(), newBrowseCommand(), newSearchCommand(), newAddCommand(),
		newRemoveCommand(), newListCommand(), newUpdateCommand(), newSyncCommand(),
		newDoctorCommand(), newProfileCommand(), newExportCommand(), newImportCommand(),
		newSeedCommand(), newValidateCommand(),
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
	cmd.SetArgs(args)
	return cmd.Execute()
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
	if os.IsNotExist(err) {
		return domain.ProjectConfig{Version: 1, Conflict: domain.ConflictFail, Harnesses: []string{"opencode"}}, nil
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
