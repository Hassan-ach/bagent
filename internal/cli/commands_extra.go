package cli

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/catalog/bulk"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/importer"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/search"
	"github.com/Hassan-ach/bagent/internal/validation"
	"github.com/spf13/cobra"
)

func newUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update [id]...",
		Short: "Show and apply catalog version changes",
		RunE: func(cmd *cobra.Command, ids []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			plan, err := a.Lifecycle.UpdatePlan(cmd.Context(), ids)
			if err != nil {
				return err
			}
			return runLifecycleApply(cmd, a, plan, boolFlag(cmd, "yes"), "Updated %d resource(s)\n")
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	return cmd
}

func newSyncCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Reconcile project state with the catalog and lockfile",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			plan, err := a.Lifecycle.SyncPlan(cmd.Context())
			if err != nil {
				return err
			}
			return runLifecycleApply(cmd, a, plan, boolFlag(cmd, "yes"), "Synchronized %d resource(s)\n")
		},
	}
	cmd.Flags().Bool("yes", false, "apply the previewed plan")
	return cmd
}

func newDoctorCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose installed configuration",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			cfg, err := loadConfig(a)
			if err != nil {
				return err
			}
			issues, err := a.Lifecycle.Doctor(cmd.Context(), cfg.Harnesses)
			if err != nil {
				return err
			}
			if len(issues) == 0 {
				out(cmd, "OK: no problems detected\n")
				return nil
			}
			for _, issue := range issues {
				out(cmd, "%-18s %s %s: %s\n", issue.Kind, issue.ID, issue.Path, issue.Message)
			}
			return fmt.Errorf("doctor found %d problem(s)", len(issues))
		},
	}
	return cmd
}

func newProfileCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Inspect and compose predefined resource profiles",
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "List available profiles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			ids := make([]string, 0, len(pmap))
			for id := range pmap {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			q := profileListQuery(cmd)
			if pickerEnabled(cmd) {
				if len(ids) == 0 {
					out(cmd, "No profiles found.\n")
					return nil
				}
				id, ok, err := runPicker(cmd, "Profiles", pickerPrompt, pickerControls,
					q, profileItems(pmap, ids))
				if err != nil {
					return err
				}
				if !ok {
					return nil
				}
				return pickProfileAction(cmd, pmap, id)
			}
			if q != "" {
				kept := ids[:0]
				for _, id := range ids {
					if search.Match(q, id, pmap[id].Description) {
						kept = append(kept, id)
					}
				}
				ids = kept
			}
			for _, id := range ids {
				out(cmd, "%-24s %s\n", id, pmap[id].Description)
			}
			return nil
		},
	}
	show := &cobra.Command{
		Use:   "show <id>",
		Short: "Show the resources in a profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			p, ok := pmap[args[0]]
			if !ok {
				return fmt.Errorf("%w: profile %s", domain.ErrNotFound, args[0])
			}
			out(cmd, "%s: %s\n", p.Name, p.Description)
			for _, id := range p.Resources {
				out(cmd, "  %s\n", id)
			}
			return nil
		},
	}
	compose := &cobra.Command{
		Use:   "compose <id>...",
		Short: "Compose profiles into a deduplicated resource list",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pmap, err := loadProfiles(cmd)
			if err != nil {
				return err
			}
			ids, err := profile.Compose(pmap, args)
			if err != nil {
				return err
			}
			for _, id := range ids {
				out(cmd, "%s\n", id)
			}
			return nil
		},
	}
	list.Flags().String("search", "", "filter profiles by id or description, or seed the interactive picker")
	list.Flags().Bool("no-tui", false, "print the table instead of opening the interactive picker")
	cmd.AddCommand(list, show, compose)
	return cmd
}

func newExportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export <dest>",
		Short: "Export project configuration and lockfile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			files, err := importer.ExportProject(a.Root, args[0])
			if err != nil {
				return err
			}
			for _, name := range files {
				out(cmd, "exported %s\n", name)
			}
			return nil
		},
	}
	return cmd
}

func newImportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import <path>...",
		Short: "Import third-party resources into the catalog",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, paths []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			category := stringFlag(cmd, "category")
			if category == "" {
				category = "general"
			}
			typ := stringFlag(cmd, "type")
			for _, path := range paths {
				var r domain.Resource
				switch typ {
				case "skill", "":
					r, err = importer.FromSKILLMD(path, category)
				case "agent":
					r, err = importer.FromAgentMD(path, category)
				case "command":
					r, err = importer.FromCommandMD(path, category)
				default:
					return fmt.Errorf("unsupported import type %q", typ)
				}
				if err != nil {
					return err
				}
				dir := filepath.Join(a.CatalogDir, filepath.FromSlash(category), r.Manifest.Type.Plural(), r.Manifest.ID)
				if err := manifest.SaveResource(dir, r); err != nil {
					return err
				}
				out(cmd, "imported %s into %s\n", r.Manifest.ID, dir)
			}
			return nil
		},
	}
	cmd.Flags().String("type", "", "resource type: skill, agent or command")
	cmd.Flags().String("category", "general", "target category path")
	return cmd
}

func newSeedCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "seed",
		Short: "Import resources from existing agent configuration directories",
		Long: "Import whole configuration trees into the catalog. Each --source is\n" +
			"name=path; conventional subdirectories (skills, agents, commands, prompts,\n" +
			"instructions, AGENTS.md, WORKFLOW-GUIDE.md) are scanned and every resource\n" +
			"is classified into a category. Without --yes nothing is written.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			var sources []bulk.Source
			for _, spec := range stringSliceFlag(cmd, "source") {
				name, path, ok := strings.Cut(spec, "=")
				if !ok || name == "" || path == "" {
					return fmt.Errorf("invalid source %q: want name=path", spec)
				}
				sources = append(sources, bulk.Source{Name: name, Root: path})
			}
			var only map[domain.ResourceType]bool
			for _, t := range stringSliceFlag(cmd, "only") {
				typ, err := domain.ParseResourceType(t)
				if err != nil {
					return err
				}
				if only == nil {
					only = map[domain.ResourceType]bool{}
				}
				only[typ] = true
			}
			report, err := bulk.Run(bulk.Options{
				Sources: sources, OutputDir: a.CatalogDir, Only: only,
				Paths:  stringSliceFlag(cmd, "paths"),
				DryRun: !boolFlag(cmd, "yes"),
			})
			if err != nil {
				return err
			}
			printReport(cmd, report, boolFlag(cmd, "yes"))
			return nil
		},
	}
	cmd.Flags().StringSlice("source", nil, "source in name=path form (repeatable)")
	cmd.Flags().StringSlice("only", nil, "limit to resource types: skills, agents, commands, rules, workflows, automations")
	cmd.Flags().StringSlice("paths", nil, "limit to top-level source directories (rules, contexts, workflows, mcp-configs, skills, agents, commands, prompts, instructions, hooks, plugins)")
	cmd.Flags().Bool("yes", false, "write the imported resources")
	return cmd
}

func printReport(cmd *cobra.Command, report bulk.Report, applied bool) {
	mode := "Would import"
	if applied {
		mode = "Imported"
	}
	out(cmd, "%s %d resource(s)\n", mode, len(report.Written))
	types := sortedKeys(report.ByType)
	for _, t := range types {
		out(cmd, "  type %-10s %d\n", t, report.ByType[t])
	}
	cats := sortedKeys(report.ByCategory)
	for _, c := range cats {
		out(cmd, "  %-28s %d\n", c, report.ByCategory[c])
	}
	if len(report.Renamed) > 0 {
		keys := make([]string, 0, len(report.Renamed))
		for k := range report.Renamed {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out(cmd, "Renamed on id collision:\n")
		for _, k := range keys {
			out(cmd, "  %s -> %s\n", k, report.Renamed[k])
		}
	}
	if len(report.Skipped) > 0 {
		out(cmd, "Skipped:\n")
		for _, s := range report.Skipped {
			out(cmd, "  %s\n", s)
		}
	}
	if !applied {
		out(cmd, "Dry run. Re-run with --yes to write.\n")
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func newValidateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate [resource-dir]",
		Short: "Validate manifests and catalog invariants",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := currentApp(cmd)
			if err != nil {
				return err
			}
			if len(args) == 1 {
				r, err := manifest.LoadResource(args[0])
				if err != nil {
					return err
				}
				if err := validation.Manifest(r.Manifest); err != nil {
					return err
				}
				out(cmd, "OK: %s\n", r.Manifest.ID)
				return nil
			}
			resources, err := a.Catalog.List(cmd.Context(), domain.ListFilter{})
			if err != nil {
				return err
			}
			if err := validation.Catalog(resources); err != nil {
				return err
			}
			out(cmd, "OK: %d resource(s) validated\n", len(resources))
			return nil
		},
	}
	return cmd
}
