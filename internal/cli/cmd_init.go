package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/detect"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/setup"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set up a project: pick languages and strategies, install the baseline",
		Long: "Interactive by default when run in a terminal: choose one or more languages\n" +
			"and strategies, then the general baseline (git, review, security, PR) is added\n" +
			"and AGENTS.md is generated as the agent entrypoint. Flags make it scriptable.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			w := &initWizard{}
			for {
				// Going back from the final question reopens the last step.
				if err := runInit(cmd, w); !errors.Is(err, tui.ErrBack) {
					return err
				}
			}
		},
	}
	cmd.Flags().StringSliceP("resource", "r", nil, "resource ID to install (repeatable)")
	cmd.Flags().StringSlice("profile", nil, "profile ID to compose")
	cmd.Flags().Bool("full", false, "include full_resources extras from the selected profiles")
	cmd.Flags().StringSliceP("language", "l", nil, "language facet, e.g. go (repeatable)")
	cmd.Flags().StringSliceP("strategy", "s", nil, "strategy facet, e.g. tdd (repeatable)")
	cmd.Flags().StringSlice("harness", []string{"opencode"}, "harness adapter(s) to render (repeatable; init only adds, edit .agents/config.yaml to remove)")
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-detect", false, "skip project detection recommendations")
	cmd.Flags().Bool("interactive", false, "force the selection prompt even without a terminal")
	cmd.Flags().Bool("no-tui", false, "use the typed prompt instead of the interactive selector")
	cmd.Flags().Bool("no-agents-md", false, "drop every instructions entrypoint (AGENTS.md, CLAUDE.md, ...)")
	cmd.Flags().Bool("no-baseline", false, "exclude the general baseline resources")
	cmd.Flags().StringSlice("exclude", nil, "resource IDs to drop from the selection (repeatable)")
	cmd.Flags().String("facets", "", "facets file (default: <catalog>/facets.yaml)")
	cmd.Flags().String("baseline", "", "baseline file (default: <catalog>/baseline.yaml)")
	return cmd
}

// initRequest is what the user asked for, by flags or by prompt.
type initRequest struct {
	resources, profiles   []string
	languages, strategies []string
	// harnesses is empty when the user did not name any.
	harnesses       []string
	includeBaseline bool
	// baseline replaces the resources of the baseline file unless nil.
	baseline []string
	prompted bool
}

func initRequestFromFlags(cmd *cobra.Command, a *app.App) (initRequest, error) {
	req := initRequest{
		resources: stringSliceFlag(cmd, "resource"), profiles: stringSliceFlag(cmd, "profile"),
		languages: stringSliceFlag(cmd, "language"), strategies: stringSliceFlag(cmd, "strategy"),
		includeBaseline: !boolFlag(cmd, "no-baseline"),
	}
	if boolFlag(cmd, "full") && len(req.profiles) == 0 {
		return req, fmt.Errorf("--full requires --profile")
	}
	if cmd.Flags().Changed("harness") {
		req.harnesses = stringSliceFlag(cmd, "harness")
	}
	return req, validateHarnesses(a, req.harnesses)
}

func (r initRequest) empty() bool {
	return len(r.resources) == 0 && len(r.profiles) == 0 && len(r.languages) == 0 && len(r.strategies) == 0
}

func runInit(cmd *cobra.Command, w *initWizard) error {
	a, err := currentApp(cmd)
	if err != nil {
		return err
	}
	a.Log.Info("init started", logging.Op("init"), logging.Path(a.Root))
	req, err := initRequestFromFlags(cmd, a)
	if err != nil {
		return err
	}
	tuiMode := interactiveTTY(cmd) && !boolFlag(cmd, "no-tui")
	if req.empty() {
		if req, err = promptInit(cmd, a, w, req, tuiMode); err != nil {
			return err
		}
	}
	ids, err := initResources(cmd, a, req)
	if err != nil {
		return err
	}
	ids = excludeResources(cmd, ids, appendUnique(nil, stringSliceFlag(cmd, "exclude")...))
	if !boolFlag(cmd, "no-detect") {
		recs, err := detect.Detect(a.Root)
		if err != nil {
			return err
		}
		if len(recs) > 0 {
			out(cmd, "Detected recommendations:\n%s\n", detect.Summarize(recs))
		}
	}
	if len(ids) == 0 {
		return fmt.Errorf("no resources selected")
	}
	warnDuplicateNames(cmd, a, ids)
	harnesses, err := initHarnesses(cmd, a, req.harnesses)
	if err != nil {
		return err
	}
	a.SetHarnesses(harnesses)
	cfg := domain.ProjectConfig{
		Version: 1, Project: baseName(a.Root), Harnesses: harnesses,
		Languages: req.languages, Strategies: req.strategies,
		Conflict: domain.ConflictFail,
	}
	for _, id := range ids {
		cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
	}
	a.Log.Info("init applying plan", logging.Op("init"), logging.Path(a.Root),
		logging.Attr("resources", ids), logging.Attr("harnesses", cfg.Harnesses))
	return previewAndConfirm(cmd, a, cfg, nil, false, func() (bool, error) {
		return confirmApply(cmd, tuiMode, boolFlag(cmd, "yes"), w.steps != nil)
	})
}

// initResources turns profiles, facets and the baseline into resource IDs.
func initResources(cmd *cobra.Command, a *app.App, req initRequest) ([]string, error) {
	ids := req.resources
	if len(req.profiles) > 0 {
		pmap, err := loadProfiles(cmd)
		if err != nil {
			return nil, err
		}
		composed, err := profile.Compose(pmap, req.profiles, boolFlag(cmd, "full"))
		if err != nil {
			return nil, err
		}
		ids = appendUnique(ids, composed...)
	}
	if len(req.languages) == 0 && len(req.strategies) == 0 && !req.prompted {
		return ids, nil
	}
	facets, err := initFacets(cmd, a)
	if err != nil {
		return nil, err
	}
	baseline := setup.Baseline{}
	if req.includeBaseline {
		if baseline, err = initBaseline(cmd, a); err != nil {
			return nil, err
		}
		if req.baseline != nil {
			baseline.Resources = req.baseline
		}
	}
	planned, err := setup.Plan(facets, baseline, setup.Selection{
		Languages: req.languages, Strategies: req.strategies, IncludeBaseline: req.includeBaseline,
	})
	if err != nil {
		return nil, err
	}
	out(cmd, "Languages: %s\n", joinOr(req.languages, "none"))
	out(cmd, "Strategies: %s\n", joinOr(req.strategies, "none"))
	out(cmd, "Baseline: %d resource(s) %s\n", len(baseline.Resources), enabledWord(req.includeBaseline))
	return appendUnique(ids, planned...), nil
}

// excludeResources drops the excluded IDs and reports what it did.
func excludeResources(cmd *cobra.Command, ids, excluded []string) []string {
	if len(excluded) == 0 {
		return ids
	}
	var applied []string
	for _, id := range excluded {
		if slices.Contains(ids, id) {
			applied = append(applied, id)
		} else {
			out(cmd, "Warning: excluded resource %s is not part of the selection\n", id)
		}
	}
	if len(applied) > 0 {
		out(cmd, "Excluded: %s\n", strings.Join(applied, ", "))
	}
	return slices.DeleteFunc(slices.Clone(ids), func(id string) bool { return slices.Contains(applied, id) })
}

// initHarnesses merges the requested harnesses into the project's. Resources
// merge across repeated inits, so harnesses must too: re-running init with one
// harness must not drop the others and leave their projections stale. A plain
// re-init keeps the configured list instead of injecting the defaults.
func initHarnesses(cmd *cobra.Command, a *app.App, requested []string) ([]string, error) {
	if err := validateHarnesses(a, requested); err != nil {
		return nil, err
	}
	harnesses := requested
	path := filepath.Join(a.Root, agentsDir, manifest.ConfigFile)
	prev, err := manifest.LoadProject(path)
	switch {
	case err == nil:
		harnesses = prev.Harnesses
		if len(requested) > 0 {
			harnesses = appendUnique(prev.Harnesses, requested...)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("read existing project config: %w (fix or remove %s to re-init)", err, path)
	}
	noAgentsMD := boolFlag(cmd, "no-agents-md")
	harnesses = ensureHarnessDefaults(a, harnesses, !noAgentsMD)
	// Explicit flags win over the merged list: --no-agents-md must
	// really drop every instructions entrypoint.
	if noAgentsMD {
		harnesses = a.Registry.WithoutEntrypoints(harnesses)
	}
	known := a.Registry.Names()
	kept := make([]string, 0, len(harnesses))
	for _, h := range harnesses {
		if !slices.Contains(known, h) {
			out(cmd, "Warning: dropping unknown harness %q from %s\n", h, path)
			continue
		}
		kept = append(kept, h)
	}
	return kept, nil
}

func initFacets(cmd *cobra.Command, a *app.App) (setup.Facets, error) {
	return setup.LoadFacets(resolveSetupFile(cmd, "facets", "facets.yaml", a.CatalogDir)...)
}

func initBaseline(cmd *cobra.Command, a *app.App) (setup.Baseline, error) {
	return setup.LoadBaseline(resolveSetupFile(cmd, "baseline", "baseline.yaml", a.CatalogDir)...)
}

func warnDuplicateNames(cmd *cobra.Command, a *app.App, ids []string) {
	seen := make(map[string]string, len(ids))
	for _, id := range ids {
		r, err := a.Catalog.Get(cmd.Context(), id)
		if err != nil {
			return
		}
		key := string(r.Manifest.Type) + "/" + r.Manifest.Name
		if prev, ok := seen[key]; ok && prev != id {
			out(cmd, "Warning: %s and %s both expose the name %q\n", prev, id, r.Manifest.Name)
			continue
		}
		seen[key] = id
	}
}

// validateHarnesses rejects adapter names this binary cannot render, instead
// of silently writing a config entry with no output.
func validateHarnesses(a *app.App, harnesses []string) error {
	known := a.Registry.Names()
	for _, h := range harnesses {
		if !slices.Contains(known, h) {
			return fmt.Errorf("unknown harness %q: available: %s", h, strings.Join(known, ", "))
		}
	}
	return nil
}

func namedItems(names []string, selected []string) []tui.Item {
	items := make([]tui.Item, 0, len(names))
	for _, name := range names {
		items = append(items, tui.Item{ID: name, Label: name, Selected: slices.Contains(selected, name)})
	}
	return items
}

func resolveSetupFile(cmd *cobra.Command, flag, name, catalogDir string) []string {
	if value := stringFlag(cmd, flag); value != "" {
		return []string{value}
	}
	return []string{filepath.Join(catalogDir, name), name}
}

// interactiveTTY reports whether both input and output are terminals, so
// piped or test runs never block on a prompt.
func interactiveTTY(cmd *cobra.Command) bool {
	return isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout())
}

func isTerminal(w interface{}) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func joinOr(values []string, fallback string) string {
	if len(values) == 0 {
		return fallback
	}
	return strings.Join(values, ", ")
}

func enabledWord(enabled bool) string {
	if enabled {
		return "included"
	}
	return "excluded"
}
