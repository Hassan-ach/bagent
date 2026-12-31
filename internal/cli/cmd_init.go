package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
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

// initWizard keeps every step, so moving back and forth loses nothing.
type initWizard struct {
	steps []*tui.Selector
	at    int
}

func (w *initWizard) add(title string, items []tui.Item) {
	s := tui.New(title, items)
	s.Back, s.Next = len(w.steps) > 0, true
	w.steps = append(w.steps, s)
}

// run walks the steps from the current one and stops on the last.
func (w *initWizard) run(pick func(*tui.Selector) error) error {
	for i, s := range w.steps {
		s.Hint = fmt.Sprintf("Step %d of %d", i+1, len(w.steps)+1)
	}
	for {
		err := pick(w.steps[w.at])
		switch {
		case errors.Is(err, tui.ErrBack):
			w.at--
		case err != nil:
			return err
		case w.at == len(w.steps)-1:
			return nil
		default:
			w.at++
		}
	}
}

func runInit(cmd *cobra.Command, w *initWizard) error {
	a, err := currentApp(cmd)
	if err != nil {
		return err
	}
	a.Log.Info("init started", logging.Op("init"), logging.Path(a.Root))
	ids := stringSliceFlag(cmd, "resource")
	profiles := stringSliceFlag(cmd, "profile")
	languages := stringSliceFlag(cmd, "language")
	strategies := stringSliceFlag(cmd, "strategy")
	includeBaseline := !boolFlag(cmd, "no-baseline")
	var baselineOverride []string
	prompted := false
	if boolFlag(cmd, "full") && len(profiles) == 0 {
		return fmt.Errorf("--full requires --profile")
	}

	var explicitHarness []string
	if cmd.Flags().Changed("harness") {
		explicitHarness = stringSliceFlag(cmd, "harness")
		if err := validateHarnesses(a, explicitHarness); err != nil {
			return err
		}
	}

	var harnessChoice []string
	tuiMode := interactiveTTY(cmd) && !boolFlag(cmd, "no-tui")
	if len(ids) == 0 && len(profiles) == 0 && len(languages) == 0 && len(strategies) == 0 {
		if tuiMode {
			in := cmd.InOrStdin().(*os.File)
			out := cmd.OutOrStdout()
			facets, err := setup.LoadFacets(resolveSetupFile(cmd, "facets", "facets.yaml", a.CatalogDir)...)
			if err != nil {
				return err
			}
			baseline, err := setup.LoadBaseline(resolveSetupFile(cmd, "baseline", "baseline.yaml", a.CatalogDir)...)
			if err != nil {
				return err
			}
			includeBaseline = !boolFlag(cmd, "no-baseline")
			if w.steps == nil {
				preselected := explicitHarness
				if len(preselected) == 0 {
					preselected = []string{"opencode"}
				}
				w.add("Harnesses to render", namedItems(a.Registry.Names(), preselected))
				w.add("Languages you are working with", namedItems(facets.LanguageNames(), nil))
				w.add("Strategies you follow", namedItems(facets.StrategyNames(), nil))
				if includeBaseline {
					w.add("Baseline: uncheck anything you do not want", namedItems(baseline.Resources, baseline.Resources))
				}
			}
			if err := w.run(func(s *tui.Selector) error { _, err := tui.Run(in, out, s); return err }); err != nil {
				return err
			}
			harnessChoice, languages, strategies = w.steps[0].Selected(), w.steps[1].Selected(), w.steps[2].Selected()
			baselineOverride = []string{}
			if includeBaseline {
				baselineOverride = w.steps[3].Selected()
			}
			if len(harnessChoice) == 0 {
				harnessChoice = []string{"opencode"}
			}
			prompted = true
		} else if boolFlag(cmd, "interactive") {
			facets, err := setup.LoadFacets(resolveSetupFile(cmd, "facets", "facets.yaml", a.CatalogDir)...)
			if err != nil {
				return err
			}
			baseline, err := setup.LoadBaseline(resolveSetupFile(cmd, "baseline", "baseline.yaml", a.CatalogDir)...)
			if err != nil {
				return err
			}
			sel, err := setup.Prompt(cmd.InOrStdin(), cmd.OutOrStdout(), facets, baseline, setup.Selection{IncludeBaseline: includeBaseline})
			if err != nil {
				return err
			}
			languages, strategies = sel.Languages, sel.Strategies
			includeBaseline = sel.IncludeBaseline
			baselineOverride = sel.BaselineResources
			prompted = true
		} else {
			return fmt.Errorf("nothing selected: pass --resource/--profile/--language/--strategy or run in a terminal")
		}
	}
	if len(profiles) > 0 {
		pmap, err := loadProfiles(cmd)
		if err != nil {
			return err
		}
		composed, err := profile.Compose(pmap, profiles, boolFlag(cmd, "full"))
		if err != nil {
			return err
		}
		ids = appendUnique(ids, composed...)
	}
	if len(languages) > 0 || len(strategies) > 0 || prompted {
		facets, err := setup.LoadFacets(resolveSetupFile(cmd, "facets", "facets.yaml", a.CatalogDir)...)
		if err != nil {
			return err
		}
		baseline := setup.Baseline{}
		if includeBaseline {
			baseline, err = setup.LoadBaseline(resolveSetupFile(cmd, "baseline", "baseline.yaml", a.CatalogDir)...)
			if err != nil {
				return err
			}
			if baselineOverride != nil {
				baseline.Resources = baselineOverride
			}
		}
		planned, err := setup.Plan(facets, baseline, setup.Selection{
			Languages: languages, Strategies: strategies, IncludeBaseline: includeBaseline,
		})
		if err != nil {
			return err
		}
		out(cmd, "Languages: %s\n", joinOr(languages, "none"))
		out(cmd, "Strategies: %s\n", joinOr(strategies, "none"))
		out(cmd, "Baseline: %d resource(s) %s\n", len(baseline.Resources), enabledWord(includeBaseline))
		ids = appendUnique(ids, planned...)
	}
	if excluded := appendUnique(nil, stringSliceFlag(cmd, "exclude")...); len(excluded) > 0 {
		drop := map[string]bool{}
		for _, id := range excluded {
			drop[id] = true
		}
		matched := map[string]bool{}
		kept := make([]string, 0, len(ids))
		for _, id := range ids {
			if drop[id] {
				matched[id] = true
				continue
			}
			kept = append(kept, id)
		}
		var applied []string
		for _, id := range excluded {
			if matched[id] {
				applied = append(applied, id)
			} else {
				out(cmd, "Warning: excluded resource %s is not part of the selection\n", id)
			}
		}
		if len(applied) > 0 {
			out(cmd, "Excluded: %s\n", strings.Join(applied, ", "))
		}
		ids = kept
	}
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

	requested := explicitHarness
	if len(harnessChoice) > 0 {
		requested = harnessChoice
	}
	if err := validateHarnesses(a, requested); err != nil {
		return err
	}
	// Resources merge across repeated inits, so harnesses must too:
	// re-running init with one harness must not drop the others (and
	// leave their projections stale). A plain re-init keeps the
	// configured list instead of injecting the defaults.
	harnesses := requested
	noAgentsMD := boolFlag(cmd, "no-agents-md")
	prevPath := filepath.Join(a.Root, agentsDir, manifest.ConfigFile)
	prev, err := manifest.LoadProject(prevPath)
	switch {
	case err == nil:
		if cmd.Flags().Changed("harness") || len(harnessChoice) > 0 {
			harnesses = appendUnique(prev.Harnesses, requested...)
		} else {
			harnesses = prev.Harnesses
		}
	case !errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("read existing project config: %w (fix or remove %s to re-init)", err, prevPath)
	}
	harnesses = ensureHarnessDefaults(a, harnesses, !noAgentsMD)
	// Explicit flags win over the merged list: --no-agents-md must
	// really drop every instructions entrypoint.
	if noAgentsMD {
		harnesses = a.Registry.WithoutEntrypoints(harnesses)
	}

	known := a.Registry.Names()
	kept := harnesses[:0]
	for _, h := range harnesses {
		if !containsString(known, h) {
			out(cmd, "Warning: dropping unknown harness %q from %s\n", h, prevPath)
			continue
		}
		kept = append(kept, h)
	}
	harnesses = kept
	a.SetHarnesses(harnesses)
	cfg := domain.ProjectConfig{
		Version: 1, Project: baseName(a.Root), Harnesses: harnesses,
		Languages: languages, Strategies: strategies,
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
		if !containsString(known, h) {
			return fmt.Errorf("unknown harness %q: available: %s", h, strings.Join(known, ", "))
		}
	}
	return nil
}

func namedItems(names []string, selected []string) []tui.Item {
	items := make([]tui.Item, 0, len(names))
	for _, name := range names {
		items = append(items, tui.Item{ID: name, Label: name, Selected: containsString(selected, name)})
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
