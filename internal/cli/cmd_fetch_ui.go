package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fetch"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

func pickFetchInteractive(cmd *cobra.Command, a *app.App, findings []fetch.Finding) ([]fetch.Finding, string, error) {
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return nil, "", fmt.Errorf("interactive selection needs a terminal")
	}
	all := findings
	for {
		findings, err := narrowFetchTypes(in, cmd.OutOrStdout(), all)
		if err != nil {
			return nil, "", err
		}
		selected, dest, err := pickFindings(cmd, a, in, findings, fetchTypeCount(all) > 1)
		if !errors.Is(err, tui.ErrBack) {
			return selected, dest, err
		}
	}
}

func fetchTypeCount(findings []fetch.Finding) int {
	types := map[domain.ResourceType]bool{}
	for _, f := range findings {
		types[f.Type] = true
	}
	return len(types)
}

// pickFindings returns tui.ErrBack when back is offered and chosen.
func pickFindings(cmd *cobra.Command, a *app.App, in *os.File, findings []fetch.Finding, back bool) ([]fetch.Finding, string, error) {
	if len(findings) == 0 {
		return nil, "", nil
	}
	items := make([]tui.Item, 0, len(findings))
	for _, f := range findings {
		items = append(items, tui.Item{
			ID:     f.Path,
			Label:  fmt.Sprintf("%-9s %-30s %s", f.Kind, f.ID, f.Path),
			Search: strings.Join([]string{f.Kind, f.ID, f.Path, f.Name, f.Desc, string(f.Type), f.Category}, " "),
		})
	}
	list := tui.New("Select resources to import", items)
	list.Back, list.Next = back, true
	for {
		chosen, err := tui.Run(in, cmd.OutOrStdout(), list)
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
		selected, err = confirmAmbiguousTypes(cmd, selected)
		if err != nil {
			return nil, "", err
		}
		where := tui.NewSingle("Where should the selected resources go?", destinationItems(a))
		where.Back = true
		dest, err := tui.RunSingle(in, cmd.OutOrStdout(), where)
		switch {
		case errors.Is(err, tui.ErrBack):
			continue
		case errors.Is(err, tui.ErrAborted):
			return nil, "", nil
		case err != nil:
			return nil, "", err
		}
		return selected, dest, nil
	}
}

func narrowFetchTypes(in *os.File, w io.Writer, findings []fetch.Finding) ([]fetch.Finding, error) {
	counts := map[domain.ResourceType]int{}
	var order []domain.ResourceType
	for _, f := range findings {
		if counts[f.Type] == 0 {
			order = append(order, f.Type)
		}
		counts[f.Type]++
	}
	if len(order) <= 1 {
		return findings, nil
	}
	sort.Slice(order, func(i, j int) bool { return order[i] < order[j] })
	items := make([]tui.Item, 0, len(order))
	for _, t := range order {
		items = append(items, tui.Item{
			ID: string(t), Label: fmt.Sprintf("%-10s %d finding(s)", t, counts[t]), Selected: true,
		})
	}
	types := tui.New("Resource types to consider", items)
	types.Next = true
	chosen, err := tui.Run(in, w, types)
	if err != nil {
		if errors.Is(err, tui.ErrAborted) {
			return nil, nil
		}
		return nil, err
	}
	wanted := map[domain.ResourceType]bool{}
	for _, id := range chosen {
		wanted[domain.ResourceType(id)] = true
	}
	kept := make([]fetch.Finding, 0, len(findings))
	for _, f := range findings {
		if wanted[f.Type] {
			kept = append(kept, f)
		}
	}
	return kept, nil
}

func confirmAmbiguousTypes(cmd *cobra.Command, selected []fetch.Finding) ([]fetch.Finding, error) {
	for i := range selected {
		if !selected[i].Ambiguous {
			continue
		}
		title := fmt.Sprintf("Detected %q for %s (%s) - choose its type", selected[i].Type, selected[i].ID, selected[i].Path)
		chosen, ok, err := runPicker(cmd, title, "", "", string(selected[i].Type), typeItems())
		if err != nil {
			return nil, err
		}
		if ok {
			selected[i].Type = domain.ResourceType(chosen)
		}
	}
	return selected, nil
}

func typeItems() []tui.Item {
	types := []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand,
		domain.TypeRule, domain.TypeWorkflow, domain.TypeAutomation,
	}
	items := make([]tui.Item, 0, len(types))
	for _, t := range types {
		items = append(items, tui.Item{ID: string(t), Label: string(t)})
	}
	return items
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
	selected, err = promptAmbiguousTypes(cmd, reader, selected)
	if err != nil {
		return nil, "", err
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

func promptAmbiguousTypes(cmd *cobra.Command, reader *bufio.Reader, selected []fetch.Finding) ([]fetch.Finding, error) {
	types := []domain.ResourceType{
		domain.TypeSkill, domain.TypeAgent, domain.TypeCommand,
		domain.TypeRule, domain.TypeWorkflow, domain.TypeAutomation,
	}
	for i := range selected {
		if !selected[i].Ambiguous {
			continue
		}
		out(cmd, "Detected %q for %s (%s).\n", selected[i].Type, selected[i].ID, selected[i].Path)
		for n, t := range types {
			out(cmd, "  [%d] %s\n", n+1, t)
		}
		out(cmd, "Type (default %s): ", selected[i].Type)
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil || n < 1 || n > len(types) {
			out(cmd, "Invalid choice, keeping %s.\n", selected[i].Type)
			continue
		}
		selected[i].Type = types[n-1]
	}
	return selected, nil
}
