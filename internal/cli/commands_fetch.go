package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/catalog"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fetch"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

func newFetchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fetch <url>",
		Short: "Clone a repository and pick resources to import",
		Long: "Clone a repository into a temporary directory, scan it for skills,\n" +
			"agents, commands, rules, hooks, scripts and other resources, then let\n" +
			"you pick what to import and where it should live:\n\n" +
			"  Project  import into <project>/catalog and install into .agents/\n" +
			"           (requires an initialized workspace)\n" +
			"  Catalog  add to the shared catalog",
		Args: cobra.ExactArgs(1),
		RunE: runFetch,
	}
	cmd.Flags().String("ref", "", "branch, tag or commit to clone (default: repository default branch)")
	cmd.Flags().Bool("refresh", false, "discard the cached clone and fetch the repository again")
	cmd.Flags().String("to", "catalog", "destination when running non-interactively: catalog or project")
	cmd.Flags().String("category", "", "catalog category when running non-interactively (default: general)")
	cmd.Flags().Bool("yes", false, "apply without prompting (selects every finding)")
	cmd.Flags().Bool("no-tui", false, "use numbered prompts instead of the TUI")
	return cmd
}

func runFetch(cmd *cobra.Command, args []string) error {
	a, err := currentApp(cmd)
	if err != nil {
		return err
	}
	to := stringFlag(cmd, "to")
	if to != "catalog" && to != "project" {
		return fmt.Errorf("invalid --to %q: use catalog or project", to)
	}

	clone, err := fetch.Clone(cmd.Context(), args[0], fetch.CloneOptions{
		Ref:     stringFlag(cmd, "ref"),
		Refresh: boolFlag(cmd, "refresh"),
	})
	if err != nil {
		return err
	}

	findings, err := fetch.Scan(clone.Dir)
	if err != nil {
		return err
	}
	if len(findings) == 0 {
		return fmt.Errorf("no importable resources found in %s", clone.Source.Name())
	}

	jsonMode := boolFlag(cmd, "json")
	interactive := interactiveTTY(cmd) && !boolFlag(cmd, "no-tui") && !boolFlag(cmd, "yes") && !jsonMode

	var selected []fetch.Finding
	dest := to
	switch {
	case interactive:
		selected, dest, err = pickFetchInteractive(cmd, a, findings)
		if err != nil {
			return err
		}
	case boolFlag(cmd, "yes"):
		selected = findings
	case jsonMode:
		return printJSON(cmd, fetchListResult(clone, findings))
	default:
		selected, dest, err = promptFetch(cmd, findings, to)
		if err != nil {
			return err
		}
	}
	if dest == "" || dest == "cancel" {
		out(cmd, "Cancelled.\n")
		return nil
	}
	if len(selected) == 0 {
		out(cmd, "Nothing selected.\n")
		return nil
	}

	dryRun := dest == "preview"
	installCatalog := ""
	var report fetch.ImportReport
	switch dest {
	case "project":
		if !isBagentWorkspace(a.Root) {
			return fmt.Errorf("%s is not a bagent workspace (missing .agents/config.yaml); run `bagent init` first", a.Root)
		}
		tmp, err := os.MkdirTemp("", "bagent-project-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		installCatalog = tmp
		report, err = fetch.Import(fetch.ImportOptions{
			Root: clone.Dir, Source: clone.Source, Revision: clone.Revision,
			Findings: selected, CatalogDir: tmp,
		})
		if err != nil {
			return err
		}
	case "catalog":
		category, err := chooseCategory(cmd, a)
		if err != nil {
			return err
		}
		if category == "" {
			out(cmd, "Cancelled.\n")
			return nil
		}
		report, err = fetch.Import(fetch.ImportOptions{
			Root: clone.Dir, Source: clone.Source, Revision: clone.Revision,
			Findings: selected, CatalogDir: a.CatalogDir, Category: category,
		})
		if err != nil {
			return err
		}
	default: // preview
		tmp, err := os.MkdirTemp("", "bagent-preview-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		report, err = fetch.Import(fetch.ImportOptions{
			Root: clone.Dir, Source: clone.Source, Revision: clone.Revision,
			Findings: selected, CatalogDir: tmp, DryRun: true,
		})
		if err != nil {
			return err
		}
	}

	if jsonMode {
		if installCatalog != "" && len(report.WrittenIDs()) > 0 {
			orig := cmd.OutOrStdout()
			cmd.SetOut(io.Discard)
			err := installFetched(cmd, a, installCatalog, report.WrittenIDs())
			cmd.SetOut(orig)
			if err != nil {
				return err
			}
		}
		destShown := a.CatalogDir
		if installCatalog != "" {
			destShown = filepath.Join(a.Root, agentsDir)
		}
		return printJSON(cmd, fetchApplyResult(clone, destShown, dryRun, report))
	}
	shownDir := a.CatalogDir
	if installCatalog != "" {
		shownDir = filepath.Join(a.Root, agentsDir)
	}
	printFetchReport(cmd, clone, shownDir, dryRun, report)
	if installCatalog != "" && len(report.WrittenIDs()) > 0 {
		return installFetched(cmd, a, installCatalog, report.WrittenIDs())
	}
	return nil
}

// pickFetchInteractive runs the checkbox selector followed by the destination menu.
func pickFetchInteractive(cmd *cobra.Command, a *app.App, findings []fetch.Finding) ([]fetch.Finding, string, error) {
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return nil, "", fmt.Errorf("interactive selection needs a terminal")
	}
	items := make([]tui.Item, 0, len(findings))
	for _, f := range findings {
		items = append(items, tui.Item{
			ID:     f.Path,
			Label:  fmt.Sprintf("%-9s %-30s %s", f.Kind, f.ID, f.Path),
			Search: strings.Join([]string{f.Kind, f.ID, f.Path, f.Name, f.Desc, string(f.Type), f.Category}, " "),
		})
	}
	chosen, err := tui.MultiSelect(in, cmd.OutOrStdout(), "Select resources to import", items)
	if err != nil {
		if errors.Is(err, tui.ErrAborted) {
			return nil, "", nil
		}
		return nil, "", err
	}
	byPath := map[string]fetch.Finding{}
	for _, f := range findings {
		byPath[f.Path] = f
	}
	selected := make([]fetch.Finding, 0, len(chosen))
	for _, p := range chosen {
		if f, ok := byPath[p]; ok {
			selected = append(selected, f)
		}
	}
	if len(selected) == 0 {
		return nil, "", nil
	}
	dest, ok, err := runPicker(cmd, "Where should the selected resources go?", "", "", "", destinationItems(a))
	if err != nil || !ok {
		return nil, "", err
	}
	return selected, dest, nil
}

func destinationItems(a *app.App) []tui.Item {
	project := "Project - install into .agents/ and regenerate AGENTS.md"
	if !isBagentWorkspace(a.Root) {
		project += "  (requires bagent init)"
	}
	return []tui.Item{
		{ID: "catalog", Label: "Catalog - shared library (" + a.CatalogDir + ")"},
		{ID: "project", Label: project},
		{ID: "preview", Label: "Preview only - show what would be imported"},
		{ID: "cancel", Label: "Cancel"},
	}
}

// promptFetch is the numbered fallback for non-TTY sessions.
func promptFetch(cmd *cobra.Command, findings []fetch.Finding, defaultTo string) ([]fetch.Finding, string, error) {
	reader := bufio.NewReader(cmd.InOrStdin())
	out(cmd, "Found %d importable resource(s):\n", len(findings))
	for i, f := range findings {
		out(cmd, "  %3d) %-9s %-28s %s\n", i+1, f.Kind, f.ID, f.Path)
	}
	out(cmd, "Select numbers (comma separated, ranges like 1-3, or 'all'): ")
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, "", err
	}
	selected, err := parseFindingSelection(line, findings)
	if err != nil {
		return nil, "", err
	}
	if len(selected) == 0 {
		return nil, "", nil
	}
	def := "1"
	if defaultTo == "project" {
		def = "2"
	}
	out(cmd, "Where should they go? [1] catalog [2] project [3] preview [4] cancel (default %s): ", def)
	line, err = reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, "", err
	}
	switch strings.TrimSpace(line) {
	case "2":
		return selected, "project", nil
	case "3":
		return selected, "preview", nil
	case "4":
		return selected, "cancel", nil
	case "":
		if def == "2" {
			return selected, "project", nil
		}
		return selected, "catalog", nil
	default:
		return selected, "catalog", nil
	}
}

// parseFindingSelection parses "1,3-5" or "all" into findings.
func parseFindingSelection(line string, findings []fetch.Finding) ([]fetch.Finding, error) {
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return nil, nil
	}
	if line == "all" {
		return append([]fetch.Finding(nil), findings...), nil
	}
	picked := map[int]bool{}
	for _, part := range strings.Split(line, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if lo, hi, ok := strings.Cut(part, "-"); ok {
			a, err1 := strconv.Atoi(strings.TrimSpace(lo))
			b, err2 := strconv.Atoi(strings.TrimSpace(hi))
			if err1 != nil || err2 != nil || a < 1 || b > len(findings) || a > b {
				return nil, fmt.Errorf("invalid range %q", part)
			}
			for i := a; i <= b; i++ {
				picked[i] = true
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > len(findings) {
			return nil, fmt.Errorf("invalid selection %q", part)
		}
		picked[n] = true
	}
	var out []fetch.Finding
	for i, f := range findings {
		if picked[i+1] {
			out = append(out, f)
		}
	}
	return out, nil
}

func isBagentWorkspace(root string) bool {
	_, err := os.Stat(filepath.Join(root, agentsDir, "config.yaml"))
	return err == nil
}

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

// installFetched installs fetched ids into the project. The extra catalog holds
// the new resources; the project's resolved catalog still provides everything
// already installed, so adapter rendering can resolve every resource.
func installFetched(cmd *cobra.Command, a *app.App, extraCatalogDir string, ids []string) error {
	extra, err := catalog.NewFS(extraCatalogDir)
	if err != nil {
		return err
	}
	merged := catalog.NewMulti("project", extra, a.Catalog)
	adapters := make([]domain.Adapter, 0, len(a.Harnesses))
	for _, name := range a.Harnesses {
		ad, err := a.Registry.Get(name)
		if err != nil {
			return err
		}
		adapters = append(adapters, ad)
	}
	projectApp, err := app.NewWithCatalog(a.Root, merged, adapters...)
	if err != nil {
		return err
	}
	projectApp.SetHarnesses(a.Harnesses)
	var render []string
	if a.AgentsOnly {
		render = []string{"agentsmd"}
	}
	return addResourcesAndApplyWithHarnesses(cmd, projectApp, ids, render, false, true)
}

// chooseCategory lets the user pick or create a catalog category.
func chooseCategory(cmd *cobra.Command, a *app.App) (string, error) {
	if !interactiveTTY(cmd) || boolFlag(cmd, "no-tui") || boolFlag(cmd, "json") {
		raw := strings.TrimSpace(stringFlag(cmd, "category"))
		if raw == "" {
			return "general", nil
		}
		return validateCategory(raw)
	}
	categories, err := a.Catalog.Categories(cmd.Context())
	if err != nil {
		return "", err
	}
	items := make([]tui.Item, 0, len(categories)+1)
	for _, c := range categories {
		items = append(items, tui.Item{ID: "cat:" + c.Path, Label: c.Path, Search: c.Path})
	}
	items = append(items, tui.Item{ID: "new", Label: "Create new category…"})
	chosen, ok, err := runPicker(cmd, "Category for imported resources", "", "", "", items)
	if err != nil || !ok {
		return "", err
	}
	if chosen != "new" {
		return strings.TrimPrefix(chosen, "cat:"), nil
	}
	out(cmd, "New category name: ")
	reader := bufio.NewReader(cmd.InOrStdin())
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return validateCategory(line)
}

// validateCategory rejects absolute or escaping category paths.
func validateCategory(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("category name is required")
	}
	if filepath.IsAbs(s) {
		return "", fmt.Errorf("category must be relative: %q", raw)
	}
	clean := filepath.ToSlash(filepath.Clean(s))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("invalid category %q", raw)
	}
	return strings.Trim(clean, "/"), nil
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
