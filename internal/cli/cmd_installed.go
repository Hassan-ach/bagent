package cli

import (
	"fmt"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/spf13/cobra"
)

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
			if len(ids) > 0 && cmd.Flags().Changed("search") {
				return fmt.Errorf("pass resource IDs or --search, not both (use --search=value to seed the picker)")
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			if len(ids) == 0 {
				if !pickerEnabled(cmd) {
					if cmd.Flags().Changed("search") {
						return fmt.Errorf("%s: pass resource IDs instead of --search", pickerDisabledReason(cmd))
					}
					return fmt.Errorf("requires at least 1 resource ID (or run in a terminal to pick interactively)")
				}
				installed, err := loadInstalled(a)
				if err != nil {
					return err
				}
				rows := installedRows(cmd.Context(), a, cmd, installed)
				if len(rows) == 0 {
					out(cmd, "No resources installed.\n")
					return nil
				}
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
			if len(plan.Actions) == 0 {
				return nil
			}
			apply, err := confirmApply(cmd, false, boolFlag(cmd, "yes"))
			if err != nil || !apply {
				return err
			}
			return applyRemoval(cmd, a, cfg, plan)
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-tui", false, "disable the interactive picker when no ID is given")
	cmd.Flags().String("search", "", "seed the picker filter (use --search=value; cannot be combined with IDs)")
	cmd.Flags().Lookup("search").NoOptDefVal = searchNoValue
	return cmd
}

// prepareRemoval checks that nothing depends on ids and prints the remove plan.
// Ids are deduplicated and unknown ids are reported instead of pretending to
// remove them.
func prepareRemoval(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, ids []string) (domain.InstallPlan, error) {
	ids = appendUnique(nil, ids...)
	entries, err := loadInstalled(a)
	if err != nil {
		return domain.InstallPlan{}, err
	}
	installed := map[string]bool{}
	for _, e := range entries {
		installed[e.ID] = true
	}
	present := make([]string, 0, len(ids))
	for _, id := range ids {
		if installed[id] {
			present = append(present, id)
		} else {
			out(cmd, "Warning: resource %s is not installed\n", id)
		}
	}
	plan := domain.InstallPlan{Actions: []domain.PlanAction{}, Reasons: map[string][]string{}}
	if len(present) == 0 {
		out(cmd, "Nothing to remove.\n")
		return plan, nil
	}
	// Check dependents against the project that remains after this batch, so
	// a resource can be removed together with what depends on it.
	remaining := cfg.Clone()
	drop := map[string]bool{}
	for _, id := range present {
		drop[id] = true
	}
	kept := remaining.Resources[:0]
	for _, sel := range remaining.Resources {
		if !drop[sel.ID] {
			kept = append(kept, sel)
		}
	}
	remaining.Resources = kept
	for _, id := range present {
		deps, err := a.Resolver.CanRemove(cmd.Context(), id, remaining)
		if err != nil {
			return domain.InstallPlan{}, err
		}
		if len(deps) > 0 {
			return domain.InstallPlan{}, fmt.Errorf("cannot remove %s: required by %s", id, strings.Join(deps, ", "))
		}
	}
	for _, id := range present {
		plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionRemove, ID: id, Because: "explicit removal"})
	}
	if err := planText(cmd, a, plan); err != nil {
		return domain.InstallPlan{}, err
	}
	return plan, nil
}

// applyRemoval drops the planned ids from the config and applies the removal plan.
func applyRemoval(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, plan domain.InstallPlan) error {
	remove := map[string]bool{}
	for _, action := range plan.Actions {
		if action.Kind == domain.ActionRemove {
			remove[action.ID] = true
		}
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
	out(cmd, "Removed %d resource(s); %d remain\n", len(remove), len(result.Installed))
	return nil
}

// installedEmptyMessage distinguishes an empty project from an empty
// filter or search result.
func installedEmptyMessage(cmd *cobra.Command, q string) string {
	if q != "" || stringFlag(cmd, "type") != "" || stringFlag(cmd, "category") != "" {
		return "No resources match."
	}
	return "No resources installed."
}

func newListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list [query]",
		Short: "List installed resources",
		Args:  maxOneQuery,
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			if typ := stringFlag(cmd, "type"); typ != "" {
				if _, err := domain.ParseResourceType(typ); err != nil {
					return err
				}
			}
			installed, err := loadInstalled(a)
			if err != nil {
				return err
			}
			rows := installedRows(cmd.Context(), a, cmd, installed)
			q, searchOn, err := searchQuery(cmd, args)
			if err != nil {
				return err
			}
			if searchOn && pickerEnabled(cmd) {
				if len(rows) == 0 {
					out(cmd, "%s\n", installedEmptyMessage(cmd, q))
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
				filtered := rows[:0]
				for _, row := range rows {
					if search.Match(q, row.ID, row.Type, row.Category) {
						filtered = append(filtered, row)
					}
				}
				rows = filtered
			}
			if boolFlag(cmd, "json") {
				return printJSON(cmd, rows)
			}
			if len(rows) == 0 {
				out(cmd, "%s\n", installedEmptyMessage(cmd, q))
				return nil
			}
			unknown := 0
			for _, row := range rows {
				if row.Type == "-" {
					unknown++
				}
				out(cmd, "%-28s %-9s %-8s %s\n", row.ID, row.Version, row.Type, row.Category)
			}
			if unknown > 0 {
				out(cmd, "Note: %d resource(s) missing catalog metadata; pass --catalog to show type/category.\n", unknown)
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("search", "", "filter by text (id, type, category); --search=text and --search text are equivalent")
	cmd.Flags().Lookup("search").NoOptDefVal = searchNoValue
	cmd.Flags().Bool("no-tui", false, "print the table instead of opening the interactive picker")
	return cmd
}
