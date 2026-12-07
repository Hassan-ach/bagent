package cli

import (
	"github.com/Hassan-ach/bagent/internal/fetch"
	"github.com/spf13/cobra"
)

func printFetchReport(cmd *cobra.Command, clone fetch.CloneResult, catalogDir string, dryRun bool, report fetch.ImportReport) {
	verb := "Imported"
	if dryRun {
		verb = "Would import"
	}
	cached := ""
	if clone.Cached {
		cached = " (cached)"
	}
	out(cmd, "fetched %s @ %s%s\n", clone.Source.Name(), revisionDisplay(clone.Revision), cached)
	out(cmd, "%s %d resource(s) into %s\n", verb, len(report.Written), catalogDir)
	for _, typ := range sortedKeys(report.ByType) {
		out(cmd, "  type %-10s %d\n", typ, report.ByType[typ])
	}
	for _, base := range sortedKeys(report.Renamed) {
		out(cmd, "  renamed %s -> %s\n", base, report.Renamed[base])
	}
	for _, s := range report.Skipped {
		out(cmd, "  skipped %s\n", s)
	}
	if dryRun {
		out(cmd, "Preview only. Nothing was written.\n")
	}
}

func revisionDisplay(rev string) string {
	if rev == "" {
		return "default branch"
	}
	return rev
}

type fetchListJSON struct {
	Source   string          `json:"source"`
	Revision string          `json:"revision"`
	Cached   bool            `json:"cached"`
	Findings []fetch.Finding `json:"findings"`
}

func fetchListResult(clone fetch.CloneResult, findings []fetch.Finding) fetchListJSON {
	return fetchListJSON{Source: clone.Source.Name(), Revision: clone.Revision, Cached: clone.Cached, Findings: findings}
}

type fetchApplyJSON struct {
	Source   string             `json:"source"`
	Revision string             `json:"revision"`
	Cached   bool               `json:"cached"`
	Catalog  string             `json:"catalog"`
	DryRun   bool               `json:"dry_run"`
	Import   fetch.ImportReport `json:"import"`
}

func fetchApplyResult(clone fetch.CloneResult, catalogDir string, dryRun bool, report fetch.ImportReport) fetchApplyJSON {
	return fetchApplyJSON{Source: clone.Source.Name(), Revision: clone.Revision, Cached: clone.Cached, Catalog: catalogDir, DryRun: dryRun, Import: report}
}
