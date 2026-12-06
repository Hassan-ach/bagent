package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/bagi/bagent/internal/detect"
	"github.com/bagi/bagent/internal/domain"
	"github.com/bagi/bagent/internal/profile"
	"github.com/spf13/cobra"
)

func newInitCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a project with selected capabilities",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			ids := stringSliceFlag(cmd, "resource")
			profiles := stringSliceFlag(cmd, "profile")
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
				return fmt.Errorf("no resources selected: pass --resource or --profile")
			}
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
			harnesses := stringSliceFlag(cmd, "harness")
			if len(harnesses) == 0 {
				harnesses = []string{"opencode"}
			}
			a.SetHarnesses(harnesses)
			cfg := domain.ProjectConfig{
				Version: 1, Project: baseName(a.Root), Harnesses: harnesses,
				Conflict: domain.ConflictFail,
			}
			for _, id := range ids {
				cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
			}
			if !boolFlag(cmd, "yes") {
				out(cmd, "Preview only. Re-run with --yes to apply.\n")
				return nil
			}
			result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
			if err != nil {
				return err
			}
			out(cmd, "Installed %d resource(s) into %s\n", len(result.Installed), a.Root+"/"+agentsDir)
			return nil
		},
	}
	cmd.Flags().StringSliceP("resource", "r", nil, "resource ID to install (repeatable)")
	cmd.Flags().StringSlice("profile", nil, "profile ID to compose")
	cmd.Flags().StringSlice("harness", []string{"opencode"}, "harness adapter(s) to render")
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-detect", false, "skip project detection recommendations")
	return cmd
}

func newAddCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <id>...",
		Short: "Add resources and their dependencies",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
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
				out(cmd, "Preview only. Re-run with --yes to apply.\n")
				return nil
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
	return cmd
}

func newRemoveCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <id>...",
		Short: "Remove resources that nothing else depends on",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			for _, id := range ids {
				deps, err := a.Resolver.CanRemove(cmd.Context(), id, cfg)
				if err != nil {
					return err
				}
				if len(deps) > 0 {
					return fmt.Errorf("cannot remove %s: required by %s", id, strings.Join(deps, ", "))
				}
			}
			plan := domain.InstallPlan{Actions: []domain.PlanAction{}, Reasons: map[string][]string{}}
			for _, id := range ids {
				plan.Actions = append(plan.Actions, domain.PlanAction{Kind: domain.ActionRemove, ID: id, Because: "explicit removal"})
			}
			if err := planText(cmd, a, plan); err != nil {
				return err
			}
			if !boolFlag(cmd, "yes") {
				out(cmd, "Preview only. Re-run with --yes to apply.\n")
				return nil
			}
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
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	return cmd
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
				r, err := a.Catalog.Get(cmd.Context(), e.ID)
				if err != nil {
					continue
				}
				if typ := stringFlag(cmd, "type"); typ != "" && string(r.Manifest.Type) != strings.TrimSuffix(typ, "s") {
					continue
				}
				if cat := stringFlag(cmd, "category"); cat != "" && r.Manifest.Category != cat {
					continue
				}
				rows = append(rows, map[string]interface{}{
					"id": e.ID, "version": e.Version, "type": string(r.Manifest.Type),
					"category": r.Manifest.Category, "direct": e.Direct,
				})
			}
			sort.Slice(rows, func(i, j int) bool { return rows[i]["id"].(string) < rows[j]["id"].(string) })
			if boolFlag(cmd, "json") {
				return printJSON(cmd, rows)
			}
			if len(rows) == 0 {
				out(cmd, "No resources installed.\n")
				return nil
			}
			for _, row := range rows {
				out(cmd, "%-28s %-9s %-8s %s\n", row["id"], row["version"], row["type"], row["category"])
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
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
	return cmd
}

func newSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Fuzzy-search the catalog",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			q := domain.Query{Text: args[0], Limit: 20}
			if typ := stringFlag(cmd, "type"); typ != "" {
				parsed, err := domain.ParseResourceType(typ)
				if err != nil {
					return err
				}
				q.Types = []domain.ResourceType{parsed}
			}
			q.Category = stringFlag(cmd, "category")
			q.Tag = stringFlag(cmd, "tag")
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
