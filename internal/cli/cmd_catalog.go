package cli

import (
	"fmt"
	"sort"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/spf13/cobra"
)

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
			if len(ids) > 0 && cmd.Flags().Changed("search") {
				return fmt.Errorf("pass resource IDs or --search, not both (use --search=value to seed the picker)")
			}
			useTUIConfirm := false
			if len(ids) == 0 {
				if !pickerEnabled(cmd) {
					if cmd.Flags().Changed("search") {
						return fmt.Errorf("%s: pass resource IDs instead of --search", pickerDisabledReason(cmd))
					}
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
				useTUIConfirm = interactiveTTY(cmd)
			}
			a.Log.Info("add resources", logging.Op("add"), logging.Path(a.Root),
				logging.Attr("resources", ids))
			return addResourcesAndApply(cmd, a, ids, useTUIConfirm, boolFlag(cmd, "yes"))
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	cmd.Flags().Bool("no-tui", false, "disable the interactive picker when no ID is given")
	cmd.Flags().String("search", "", "seed the picker filter (use --search=value; cannot be combined with IDs)")
	cmd.Flags().Lookup("search").NoOptDefVal = searchNoValue
	return cmd
}

func newBrowseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "browse [query]",
		Short: "Browse the catalog by category and type",
		Args:  maxOneQuery,
		RunE: func(cmd *cobra.Command, args []string) error {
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
			q, searchOn, err := searchQuery(cmd, args)
			if err != nil {
				return err
			}
			if searchOn && pickerEnabled(cmd) {
				if len(resources) == 0 {
					out(cmd, "%s\n", catalogEmptyMessage(q, filter))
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
				out(cmd, "%s\n", catalogEmptyMessage(q, filter))
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("search", "", "filter by text (id, name, description, tags); --search=text and --search text are equivalent")
	cmd.Flags().Lookup("search").NoOptDefVal = searchNoValue
	cmd.Flags().Bool("no-tui", false, "print the grouped list instead of opening the interactive picker")
	return cmd
}

// catalogEmptyMessage distinguishes an empty catalog from an empty filter
// or search result.
func catalogEmptyMessage(q string, filter domain.ListFilter) string {
	if q != "" || filter.Category != "" || filter.Type != "" || filter.Tag != "" {
		return "No resources match."
	}
	return "Catalog is empty."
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
			"resource to install. Without a query and outside a terminal, --type,\n" +
			"--category and --tag print every matching resource as a plain listing\n" +
			"(the query path is capped at 20 ranked matches).",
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
				if interactiveTTY(cmd) && !boolFlag(cmd, "json") {
					return interactiveSearch(cmd, a, q)
				}
				if q.Category != "" || q.Tag != "" || len(q.Types) > 0 {
					return listSearchFilters(cmd, a, q)
				}
				if boolFlag(cmd, "json") {
					return fmt.Errorf("search --json needs a query or filters")
				}
				return fmt.Errorf("search needs a query or filters when not attached to a terminal")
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
				out(cmd, "No resources match.\n")
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "filter by resource type")
	cmd.Flags().String("category", "", "filter by category")
	cmd.Flags().String("tag", "", "filter by tag")
	return cmd
}

// listFilterFor turns a search query's filters into a catalog list filter.
func listFilterFor(q domain.Query) domain.ListFilter {
	filter := domain.ListFilter{Category: q.Category, Tag: q.Tag}
	if len(q.Types) > 0 {
		filter.Type = q.Types[0]
	}
	return filter
}

// listSearchFilters prints catalog resources matching type/category/tag
// filters when no text query was given.
func listSearchFilters(cmd *cobra.Command, a *app.App, q domain.Query) error {
	resources, err := a.Catalog.List(cmd.Context(), listFilterFor(q))
	if err != nil {
		return err
	}
	if boolFlag(cmd, "json") {
		rows := make([]map[string]interface{}, 0, len(resources))
		for _, r := range resources {
			rows = append(rows, map[string]interface{}{
				"id": r.Manifest.ID, "score": 0,
				"type": string(r.Manifest.Type), "category": r.Manifest.Category,
			})
		}
		return printJSON(cmd, rows)
	}
	for _, r := range resources {
		out(cmd, "%-28s %-8s %s\n", r.Manifest.ID, r.Manifest.Type, r.Manifest.Category)
	}
	if len(resources) == 0 {
		out(cmd, "No resources match.\n")
	}
	return nil
}

// interactiveSearch opens a live-filtering list of catalog resources and then
// routes the chosen resource through the install/preview/cancel flow.
func interactiveSearch(cmd *cobra.Command, a *app.App, q domain.Query) error {
	filter := listFilterFor(q)
	resources, err := a.Catalog.List(cmd.Context(), filter)
	if err != nil {
		return err
	}
	if len(resources) == 0 {
		out(cmd, "%s\n", catalogEmptyMessage(q.Text, filter))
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
