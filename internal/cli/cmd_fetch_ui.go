package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/fetch"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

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
	selected, err := fetch.ParseSelection(line, findings)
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
