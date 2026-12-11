package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
			"  Project  keep in the project's local catalog (.agents/fetched)\n" +
			"           and install into .agents/ (requires an initialized workspace)\n" +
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
	jsonMode := boolFlag(cmd, "json")
	interactive := interactiveTTY(cmd) && !boolFlag(cmd, "no-tui") && !boolFlag(cmd, "yes") && !jsonMode
	opts := fetch.RunOptions{
		URL: args[0], Ref: stringFlag(cmd, "ref"), Refresh: boolFlag(cmd, "refresh"),
		To: stringFlag(cmd, "to"), Yes: boolFlag(cmd, "yes"), JSON: jsonMode,
		CatalogDir: a.CatalogDir, ProjectRoot: a.Root,
		Workspace:      isBagentWorkspace(a.Root),
		ChooseCategory: func() (string, error) { return chooseCategory(cmd, a) },
	}
	if interactive {
		opts.Pick = func(findings []fetch.Finding) ([]fetch.Finding, string, error) {
			return pickFetchInteractive(cmd, a, findings)
		}
	} else if !opts.Yes && !jsonMode {
		opts.Prompt = func(findings []fetch.Finding, to string) ([]fetch.Finding, string, error) {
			return promptFetch(cmd, findings, to)
		}
	}

	res, err := fetch.RunCLI(cmd.Context(), opts)
	if err != nil {
		return err
	}
	if res.TempDir != "" {
		defer os.RemoveAll(res.TempDir)
	}
	if res.ListOnly {
		return printJSON(cmd, fetchListResult(res.Clone, res.Findings))
	}
	if res.Dest == "" || res.Dest == "cancel" {
		out(cmd, "Cancelled.\n")
		return nil
	}
	if res.Selected == 0 {
		out(cmd, "Nothing selected.\n")
		return nil
	}

	if jsonMode {
		if res.InstallCatalog != "" && len(res.Report.WrittenIDs()) > 0 {
			orig := cmd.OutOrStdout()
			cmd.SetOut(io.Discard)
			err := installFetched(cmd, a, res.InstallCatalog, res.Report.WrittenIDs())
			cmd.SetOut(orig)
			if err != nil {
				return err
			}
		}
		destShown := a.CatalogDir
		if res.InstallCatalog != "" {
			destShown = res.InstallCatalog
		}
		return printJSON(cmd, fetchApplyResult(res.Clone, destShown, res.DryRun, res.Report))
	}
	shownDir := a.CatalogDir
	if res.InstallCatalog != "" {
		shownDir = res.InstallCatalog
	}
	printFetchReport(cmd, res.Clone, shownDir, res.DryRun, res.Report)
	if res.InstallCatalog != "" && len(res.Report.WrittenIDs()) > 0 {
		return installFetched(cmd, a, res.InstallCatalog, res.Report.WrittenIDs())
	}
	return nil
}

// requireWorkspace returns the standard error for an uninitialized project.
func requireWorkspace(root string) error {
	if isBagentWorkspace(root) {
		return nil
	}
	return fmt.Errorf("%s is not a bagent workspace (missing .agents/config.yaml); run `bagent init` first", root)
}

func isBagentWorkspace(root string) bool {
	_, err := os.Stat(filepath.Join(root, agentsDir, "config.yaml"))
	return err == nil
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
	adapterList := make([]domain.Adapter, 0, len(a.Harnesses))
	for _, name := range a.Harnesses {
		ad, err := a.Registry.Get(name)
		if err != nil {
			return err
		}
		adapterList = append(adapterList, ad)
	}
	projectApp, err := app.NewWithCatalog(a.Root, merged, adapterList...)
	if err != nil {
		return err
	}
	projectApp.SetHarnesses(a.Harnesses)
	projectApp.AgentsOnly = a.AgentsOnly
	projectApp.Installer.SetAgentsOnly(a.AgentsOnly)
	return addResourcesAndApplyWithHarnesses(cmd, projectApp, ids, nil, false, true)
}

// chooseCategory lets the user pick or create a catalog category.
func chooseCategory(cmd *cobra.Command, a *app.App) (string, error) {
	if !interactiveTTY(cmd) || boolFlag(cmd, "no-tui") || boolFlag(cmd, "json") {
		raw := strings.TrimSpace(stringFlag(cmd, "category"))
		if raw == "" {
			return "general", nil
		}
		return fetch.ValidateCategory(raw)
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
	return fetch.ValidateCategory(line)
}
