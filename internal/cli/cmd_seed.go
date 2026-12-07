package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/catalog/bulk"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/spf13/cobra"
)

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
