package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bagi/bagent/internal/app"
	"github.com/bagi/bagent/internal/detect"
	"github.com/bagi/bagent/internal/domain"
	"github.com/bagi/bagent/internal/profile"
	"github.com/bagi/bagent/internal/search"
	"github.com/bagi/bagent/internal/setup"
	"github.com/bagi/bagent/internal/tui"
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
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			ids := stringSliceFlag(cmd, "resource")
			profiles := stringSliceFlag(cmd, "profile")
			languages := stringSliceFlag(cmd, "language")
			strategies := stringSliceFlag(cmd, "strategy")
			includeBaseline := !boolFlag(cmd, "no-baseline")
			var baselineOverride []string
			prompted := false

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
					languages, err = tui.MultiSelect(in, out, "Languages you are working with", namedItems(facets.LanguageNames(), nil))
					if err != nil {
						return err
					}
					strategies, err = tui.MultiSelect(in, out, "Strategies you follow", namedItems(facets.StrategyNames(), nil))
					if err != nil {
						return err
					}
					includeBaseline = !boolFlag(cmd, "no-baseline")
					baselineOverride = []string{}
					if includeBaseline {
						kept, err := tui.MultiSelect(in, out, "Baseline: uncheck anything you do not want",
							namedItems(baseline.Resources, baseline.Resources))
						if err != nil {
							return err
						}
						baselineOverride = kept
					}
					registered := append(a.Registry.Names(), "generic")
					harnessChoice, err = tui.MultiSelect(in, out, "Harnesses to render", namedItems(registered, []string{"opencode"}))
					if err != nil {
						return err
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
				pmap, err := profile.Load(stringFlag(cmd, "profiles-dir"))
				if err != nil {
					return err
				}
				composed, err := profile.Compose(pmap, profiles)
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
			if excluded := stringSliceFlag(cmd, "exclude"); len(excluded) > 0 {
				drop := map[string]bool{}
				for _, id := range excluded {
					drop[id] = true
				}
				kept := make([]string, 0, len(ids))
				for _, id := range ids {
					if !drop[id] {
						kept = append(kept, id)
					}
				}
				out(cmd, "Excluded: %s\n", strings.Join(excluded, ", "))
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
			harnesses := stringSliceFlag(cmd, "harness")
			if len(harnessChoice) > 0 {
				harnesses = harnessChoice
			}
			if len(harnesses) == 0 {
				harnesses = []string{"opencode"}
			}
			if !boolFlag(cmd, "no-agents-md") && !containsString(harnesses, "generic") && !containsString(harnesses, "agentsmd") {
				harnesses = append(harnesses, "agentsmd")
			}
			a.SetHarnesses(harnesses)
			cfg := domain.ProjectConfig{
				Version: 1, Project: baseName(a.Root), Harnesses: harnesses,
				Languages: languages, Strategies: strategies,
				Conflict: domain.ConflictFail,
			}
			for _, id := range ids {
				cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
			}
			return previewAndApply(cmd, a, ids, cfg, tuiMode, boolFlag(cmd, "yes"))
		},
	}
	cmd.Flags().StringSliceP("resource", "r", nil, "resource ID to install (repeatable)")
	cmd.Flags().StringSlice("profile", nil, "profile ID to compose")
	cmd.Flags().StringSliceP("language", "l", nil, "language facet, e.g. go (repeatable)")
	cmd.Flags().StringSliceP("strategy", "s", nil, "strategy facet, e.g. tdd (repeatable)")
	cmd.Flags().StringSlice("harness", []string{"opencode"}, "harness adapter(s) to render, or generic")
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-detect", false, "skip project detection recommendations")
	cmd.Flags().Bool("interactive", false, "force the selection prompt even without a terminal")
	cmd.Flags().Bool("no-tui", false, "use the typed prompt instead of the interactive selector")
	cmd.Flags().Bool("no-agents-md", false, "do not generate the AGENTS.md entrypoint")
	cmd.Flags().Bool("no-baseline", false, "exclude the general baseline resources")
	cmd.Flags().StringSlice("exclude", nil, "resource IDs to drop from the selection (repeatable)")
	cmd.Flags().String("facets", "", "facets file (default: <catalog>/facets.yaml)")
	cmd.Flags().String("baseline", "", "baseline file (default: <catalog>/baseline.yaml)")
	return cmd
}

// previewAndApply resolves ids, previews the plan, asks what to do when
// interactive, then installs. It is shared by add and interactive search.
func previewAndApply(cmd *cobra.Command, a *app.App, ids []string, cfg domain.ProjectConfig, useTUI, assumeYes bool) error {
	installed, err := loadInstalled(a)
	if err != nil {
		return err
	}
	plan, err := a.Resolver.Resolve(cmd.Context(), ids, installed, a.Catalog)
	if err != nil {
		return err
	}
	if err := planText(cmd, a, plan); err != nil {
		return err
	}
	if !assumeYes {
		if useTUI {
			in := cmd.InOrStdin().(*os.File)
			action, err := tui.SingleSelect(in, cmd.OutOrStdout(), "What do you want to do?", []tui.Item{
				{ID: "write", Label: "Write the files"},
				{ID: "preview", Label: "Preview only (nothing written)"},
				{ID: "cancel", Label: "Cancel"},
			})
			if err != nil {
				if errors.Is(err, tui.ErrAborted) {
					return nil
				}
				return err
			}
			switch action {
			case "cancel":
				return nil
			case "preview":
				out(cmd, "Preview only. Nothing was written.\n")
				return nil
			}
		} else {
			out(cmd, "Preview only. Re-run with --yes to apply.\n")
			return nil
		}
	}
	result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
	if err != nil {
		return err
	}
	out(cmd, "Installed %d resource(s) into %s\n", len(result.Installed), a.Root+"/"+agentsDir)
	if containsString(cfg.Harnesses, "agentsmd") || containsString(cfg.Harnesses, "generic") {
		out(cmd, "AGENTS.md is the agent entrypoint; details live in .agents/.\n")
	}
	return nil
}

// namedItems builds selector items, checking those in selected.
func namedItems(names []string, selected []string) []tui.Item {
	items := make([]tui.Item, 0, len(names))
	for _, name := range names {
		items = append(items, tui.Item{ID: name, Label: name, Selected: containsString(selected, name)})
	}
	return items
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// resolveSetupFile checks the flag, then the catalog directory, then the cwd.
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

func newAddCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add [id...]",
		Short: "Add resources and their dependencies (opens picker when no ID is given)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			fromPicker := false
			if len(ids) == 0 {
				if !pickerEnabled(cmd) {
					return fmt.Errorf("requires at least 1 resource ID (or run in a terminal to pick interactively)")
				}
				resources, err := a.Catalog.List(cmd.Context(), domain.ListFilter{})
				if err != nil {
					return err
				}
				if len(resources) == 0 {
					out(cmd, "Catalog is empty.\n")
					return nil
				}
				installedMap := map[string]bool{}
				if entries, err := loadInstalled(a); err == nil {
					for _, e := range entries {
						installedMap[e.ID] = true
					}
				}
				q, _ := searchFlag(cmd)
				id, ok, err := runPicker(cmd, "Add resource", pickerPrompt, pickerControls, q, catalogItems(resources, installedMap))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				ids = []string{id}
				fromPicker = true
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			installed, err := loadInstalled(a)
			if err != nil {
				return err
			}
			all := appendUnique(selectedIDs(cfg), ids...)
			plan, err := a.Resolver.Resolve(cmd.Context(), all, installed, a.Catalog)
			if err != nil {
				return err
			}
			if err := planText(cmd, a, plan); err != nil {
				return err
			}
			if !boolFlag(cmd, "yes") {
				if fromPicker && interactiveTTY(cmd) {
					in := cmd.InOrStdin().(*os.File)
					action, err := tui.SingleSelect(in, cmd.OutOrStdout(), "What do you want to do?", []tui.Item{
						{ID: "write", Label: "Write the files"},
						{ID: "preview", Label: "Preview only (nothing written)"},
						{ID: "cancel", Label: "Cancel"},
					})
					if err != nil {
						if errors.Is(err, tui.ErrAborted) {
							return nil
						}
						return err
					}
					switch action {
					case "cancel":
						return nil
					case "preview":
						out(cmd, "Preview only. Nothing was written.\n")
						return nil
					}
				} else {
					out(cmd, "Preview only. Re-run with --yes to apply.\n")
					return nil
				}
			}
			for _, id := range ids {
				cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
			}
			cfg.Resources = dedupeSelected(cfg.Resources)
			a.SetHarnesses(cfg.Harnesses)
			result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
			if err != nil {
				return err
			}
			out(cmd, "Installed %d resource(s)\n", len(result.Installed))
			return nil
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-tui", false, "disable the interactive picker when no ID is given")
	cmd.Flags().String("search", "", "seed the picker filter (omit value to just open picker)")
	cmd.Flags().Lookup("search").NoOptDefVal = " "
	return cmd
}

func newRemoveCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove [id...]",
		Short: "Remove resources that nothing else depends on (opens picker when no ID is given)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			if len(ids) == 0 {
				if !pickerEnabled(cmd) {
					return fmt.Errorf("requires at least 1 resource ID (or run in a terminal to pick interactively)")
				}
				installed, err := loadInstalled(a)
				if err != nil {
					return err
				}
				if len(installed) == 0 {
					out(cmd, "No resources installed.\n")
					return nil
				}
				rows := make([]map[string]interface{}, 0, len(installed))
				for _, e := range installed {
					row := map[string]interface{}{"id": e.ID, "version": e.Version, "type": "-", "category": "-"}
					if r, err := a.Catalog.Get(cmd.Context(), e.ID); err == nil {
						row["type"] = string(r.Manifest.Type)
						row["category"] = r.Manifest.Category
					}
					rows = append(rows, row)
				}
				sort.Slice(rows, func(i, j int) bool { return rows[i]["id"].(string) < rows[j]["id"].(string) })
				q, _ := searchFlag(cmd)
				id, ok, err := runPicker(cmd, "Remove resource", pickerPrompt, pickerControls, q, installedItems(rows))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				return removePicked(cmd, a, id)
			}
			plan, err := prepareRemoval(cmd, a, cfg, ids)
			if err != nil {
				return err
			}
			if !boolFlag(cmd, "yes") {
				out(cmd, "Preview only. Re-run with --yes to apply.\n")
				return nil
			}
			return applyRemoval(cmd, a, cfg, ids, plan)
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-tui", false, "disable the interactive picker when no ID is given")
	cmd.Flags().String("search", "", "seed the picker filter (omit value to just open picker)")
	cmd.Flags().Lookup("search").NoOptDefVal = " "
	return cmd
}

// prepareRemoval checks that nothing depends on ids and prints the remove plan.
func prepareRemoval(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, ids []string) (domain.InstallPlan, error) {
	for _, id := range ids {
		deps, err := a.Resolver.CanRemove(cmd.Context(), id, cfg)
		if err != nil {
			return domain.InstallPlan{}, err
		}
		if len(deps) > 0 {
			return domain.InstallPlan{}, fmt.Errorf("cannot remove %s: required by %s", id, strings.Join(deps, ", "))
		}
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{}, Reasons: map[string][]string{}}
	for _, id := range ids {
		plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionRemove, ID: id, Because: "explicit removal"})
	}
	if err := planText(cmd, a, plan); err != nil {
		return domain.InstallPlan{}, err
	}
	return plan, nil
}

// applyRemoval drops ids from the config and applies the removal plan.
func applyRemoval(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, ids []string, plan domain.InstallPlan) error {
	remove := map[string]bool{}
	for _, id := range ids {
		remove[id] = true
	}
	kept := cfg.Resources[:0]
	for _, sel := range cfg.Resources {
		if !remove[sel.ID] {
			kept = append(kept, sel)
		}
	}
	cfg.Resources = kept
	a.SetHarnesses(cfg.Harnesses)
	result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
	if err != nil {
		return err
	}
	out(cmd, "Removed %d resource(s); %d remain\n", len(ids), len(result.Installed))
	return nil
}

func newListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List installed resources",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			installed, err := loadInstalled(a)
			if err != nil {
				return err
			}
			rows := []map[string]interface{}{}
			for _, e := range installed {
				rType, rCategory := "-", "-"
				if r, err := a.Catalog.Get(cmd.Context(), e.ID); err == nil {
					rType = string(r.Manifest.Type)
					rCategory = r.Manifest.Category
				}
				if typ := stringFlag(cmd, "type"); typ != "" && rType != "-" && rType != strings.TrimSuffix(typ, "s") {
					continue
				}
				if cat := stringFlag(cmd, "category"); cat != "" && rCategory != "-" && rCategory != cat {
					continue
				}
				rows = append(rows, map[string]interface{}{
					"id": e.ID, "version": e.Version, "type": rType,
					"category": rCategory, "direct": e.Direct,
				})
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i]["id"].(string) < rows[j]["id"].(string) })
			q, searchOn := searchFlag(cmd)
			if searchOn && pickerEnabled(cmd) {
				if len(rows) == 0 {
					out(cmd, "No resources installed.\n")
					return nil
				}
				id, ok, err := runPicker(cmd, "Installed resources", pickerPrompt, pickerControls,
					q, installedItems(rows))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				return removePicked(cmd, a, id)
			}
			if q != "" {
				kept := rows[:0]
				for _, row := range rows {
					if search.Match(q, fmt.Sprint(row["id"]), fmt.Sprint(row["type"]), fmt.Sprint(row["category"])) {
						kept = append(kept, row)
					}
				}
				rows = kept
			}
			if boolFlag(cmd, "json") {
				return printJSON(cmd, rows)
			}
			if len(rows) == 0 {
				out(cmd, "No resources installed.\n")
				return nil
			}
			unknown := 0
			for _, row := range rows {
				if row["type"] == "-" {
					unknown++
				}
				out(cmd, "%-28s %-9s %-8s %s\n", row["id"], row["version"], row["type"], row["category"])
			}
			if unknown > 0 {
				out(cmd, "Note: %d resource(s) missing catalog metadata; pass --catalog to show type/category.\n", unknown)
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("search", "", "filter by text (id, type, category); omit value to open the interactive picker")
	cmd.Flags().Lookup("search").NoOptDefVal = " "
	cmd.Flags().Bool("no-tui", false, "print the table instead of opening the interactive picker")
	return cmd
}

func newBrowseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "browse",
		Short: "Browse the catalog by category and type",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			typ := stringFlag(cmd, "type")
			var filter domain.ListFilter
			if typ != "" {
				parsed, err := domain.ParseResourceType(typ)
				if err != nil {
					return err
				}
				filter.Type = parsed
			}
			filter.Category = stringFlag(cmd, "category")
			resources, err := a.Catalog.List(cmd.Context(), filter)
			if err != nil {
				return err
			}
			q, searchOn := searchFlag(cmd)
			if searchOn && pickerEnabled(cmd) {
				if len(resources) == 0 {
					out(cmd, "Catalog is empty.\n")
					return nil
				}
				installed := map[string]bool{}
				if entries, err := loadInstalled(a); err == nil {
					for _, e := range entries {
						installed[e.ID] = true
					}
				}
				id, ok, err := runPicker(cmd, "Browse catalog", pickerPrompt, pickerControls,
					q, catalogItems(resources, installed))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				return installResources(cmd, a, []string{id})
			}
			if q != "" {
				resources = filterResources(resources, q)
			}
			if boolFlag(cmd, "json") {
				return printJSON(cmd, resourcesToRows(resources))
			}
			byCategory := map[string][]string{}
			for _, r := range resources {
				byCategory[r.Manifest.Category] = append(byCategory[r.Manifest.Category], r.Manifest.ID+" ("+string(r.Manifest.Type)+")")
			}
			cats := make([]string, 0, len(byCategory))
			for cat := range byCategory {
				cats = append(cats, cat)
			}
			sort.Strings(cats)
			for _, cat := range cats {
				out(cmd, "%s:\n", cat)
				sort.Strings(byCategory[cat])
				for _, item := range byCategory[cat] {
					out(cmd, "  %s\n", item)
				}
			}
			if len(cats) == 0 {
				out(cmd, "Catalog is empty.\n")
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("search", "", "filter by text (id, name, description, tags); omit value to open the interactive picker")
	cmd.Flags().Lookup("search").NoOptDefVal = " "
	cmd.Flags().Bool("no-tui", false, "print the grouped list instead of opening the interactive picker")
	return cmd
}

// filterResources keeps resources matching q across their metadata.
func filterResources(resources []domain.Resource, q string) []domain.Resource {
	out := make([]domain.Resource, 0, len(resources))
	for _, r := range resources {
		fields := append([]string{r.Manifest.ID, r.Manifest.Name, r.Manifest.Description, r.Manifest.Category}, r.Manifest.Tags...)
		if search.Match(q, fields...) {
			out = append(out, r)
		}
	}
	return out
}

func newSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search [query]",
		Short: "Fuzzy-search the catalog",
		Long: "With a query, prints ranked matches. Without a query in a terminal,\n" +
			"opens a live search bar: type to filter, scroll to browse, and pick a\n" +
			"resource to install.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			q := domain.Query{Limit: 20}
			if len(args) > 0 {
				q.Text = args[0]
			}
			if typ := stringFlag(cmd, "type"); typ != "" {
				parsed, err := domain.ParseResourceType(typ)
				if err != nil {
					return err
				}
				q.Types = []domain.ResourceType{parsed}
			}
			q.Category = stringFlag(cmd, "category")
			q.Tag = stringFlag(cmd, "tag")

			if q.Text == "" {
				if boolFlag(cmd, "json") {
					return fmt.Errorf("search --json needs a query")
				}
				if !interactiveTTY(cmd) {
					return fmt.Errorf("search needs a query when not attached to a terminal")
				}
				return interactiveSearch(cmd, a, q)
			}

			results, err := a.Catalog.Search(cmd.Context(), q)
			if err != nil {
				return err
			}
			if boolFlag(cmd, "json") {
				rows := []map[string]interface{}{}
				for _, r := range results {
					rows = append(rows, map[string]interface{}{
						"id": r.Resource.Manifest.ID, "score": r.Score,
						"type": string(r.Resource.Manifest.Type), "category": r.Resource.Manifest.Category,
					})
				}
				return printJSON(cmd, rows)
			}
			for _, r := range results {
				out(cmd, "%.2f  %-28s %-8s %s\n", r.Score, r.Resource.Manifest.ID, r.Resource.Manifest.Type, r.Resource.Manifest.Category)
			}
			if len(results) == 0 {
				out(cmd, "No matches.\n")
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("tag", "", "filter by tag")
	return cmd
}

// interactiveSearch opens a live-filtering list of catalog resources and then
// routes the chosen resource through the install/preview/cancel flow.
func interactiveSearch(cmd *cobra.Command, a *app.App, q domain.Query) error {
	filter := domain.ListFilter{Category: q.Category, Tag: q.Tag}
	if len(q.Types) > 0 {
		filter.Type = q.Types[0]
	}
	resources, err := a.Catalog.List(cmd.Context(), filter)
	if err != nil {
		return err
	}
	if len(resources) == 0 {
		out(cmd, "Catalog is empty.\n")
		return nil
	}
	installed := map[string]bool{}
	if entries, err := loadInstalled(a); err == nil {
		for _, e := range entries {
			installed[e.ID] = true
		}
	}
	id, ok, err := runPicker(cmd, "Search catalog", pickerPrompt, pickerControls,
		q.Text, catalogItems(resources, installed))
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	return installResources(cmd, a, []string{id})
}

func resourcesToRows(resources []domain.Resource) []map[string]interface{} {
	rows := make([]map[string]interface{}, 0, len(resources))
	for _, r := range resources {
		rows = append(rows, map[string]interface{}{
			"id": r.Manifest.ID, "name": r.Manifest.Name, "version": r.Manifest.Version,
			"type": string(r.Manifest.Type), "category": r.Manifest.Category,
			"description": r.Manifest.Description, "tags": r.Manifest.Tags,
		})
	}
	return rows
}

func appendUnique(base []string, extra ...string) []string {
	seen := map[string]bool{}
	for _, id := range base {
		seen[id] = true
	}
	out := append([]string(nil), base...)
	for _, id := range extra {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func dedupeSelected(in []domain.SelectedResource) []domain.SelectedResource {
	seen := map[string]bool{}
	out := make([]domain.SelectedResource, 0, len(in))
	for _, sel := range in {
		if seen[sel.ID] {
			continue
		}
		seen[sel.ID] = true
		out = append(out, sel)
	}
	return out
}

func baseName(path string) string {
	clean := strings.TrimRight(path, "/")
	if clean == "" {
		return "."
	}
	parts := strings.Split(clean, "/")
	return parts[len(parts)-1]
}
