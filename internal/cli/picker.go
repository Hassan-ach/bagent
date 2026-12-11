package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

const (
	pickerPrompt   = "search> "
	pickerControls = "type to filter · ↑/↓ scroll · enter select · esc cancel"
	// searchNoValue is the NoOptDefVal sentinel for a bare --search.
	searchNoValue = " "
)

// profileListQuery returns the table-filter or picker seed query for profile
// list, accepting both `--search value` and a bare positional query.
func profileListQuery(cmd *cobra.Command, args []string) (string, error) {
	q, _, err := searchQuery(cmd, args)
	return q, err
}

// pickerDisabledReason explains why the interactive picker is unavailable.
func pickerDisabledReason(cmd *cobra.Command) string {
	if boolFlag(cmd, "no-tui") {
		return "the picker is disabled by --no-tui"
	}
	if boolFlag(cmd, "json") {
		return "the picker is disabled by --json"
	}
	return "the interactive picker needs a terminal"
}

// searchFlag reports whether --search was provided and returns its query.
// The flag is configured with NoOptDefVal so `--search` (no value) opens the
// picker with an empty seed instead of failing to parse.
func searchFlag(cmd *cobra.Command) (string, bool) {
	f := cmd.Flags().Lookup("search")
	if f == nil || !f.Changed {
		return "", false
	}
	// When passed as `--search` with no value, NoOptDefVal gives a sentinel space.
	q := strings.TrimSpace(stringFlag(cmd, "search"))
	return q, true
}

// searchQuery combines --search with an optional positional query. pflag
// leaves the value of an optional-value flag (`--search value`) as a
// positional argument, so the positional fills in when the flag has no value.
// Both forms with different values is ambiguous and rejected.
func searchQuery(cmd *cobra.Command, args []string) (string, bool, error) {
	q, searchOn := searchFlag(cmd)
	if len(args) == 0 {
		return q, searchOn, nil
	}
	arg := strings.TrimSpace(args[0])
	if arg == "" {
		return q, searchOn, nil
	}
	if q != "" && !strings.EqualFold(q, arg) {
		return "", false, fmt.Errorf("ambiguous search: --search %q and argument %q", q, arg)
	}
	return arg, searchOn, nil
}

// maxOneQuery caps positional arguments for commands whose only positional
// meaning is a search query.
func maxOneQuery(cmd *cobra.Command, args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("multi-word search must be quoted: %q", strings.Join(args, " "))
	}
	return nil
}

// pickerEnabled reports whether a command should open the interactive picker
// instead of printing text. Non-terminals, --json, and --no-tui keep the plain
// output so scripts and tests never block.
func pickerEnabled(cmd *cobra.Command) bool {
	return !boolFlag(cmd, "json") &&
		!boolFlag(cmd, "no-tui") &&
		interactiveTTY(cmd)
}

// runPicker opens a live-filtering single-choice list seeded with query. It
// returns ok=false when the user cancels with Esc or Ctrl-C.
func runPicker(cmd *cobra.Command, title, prompt, controls, query string, items []tui.Item) (string, bool, error) {
	sel := tui.NewSingle(title, items)
	if prompt != "" {
		sel.Prompt = prompt
	}
	if controls != "" {
		sel.Controls = controls
	}
	sel.SetFilter(query)
	id, err := tui.RunSingle(cmd.InOrStdin().(*os.File), cmd.OutOrStdout(), sel)
	if err != nil {
		if errors.Is(err, tui.ErrAborted) {
			return "", false, nil
		}
		return "", false, err
	}
	return id, true, nil
}

// catalogItems converts catalog resources into selectable, searchable rows.
func catalogItems(resources []domain.Resource, installed map[string]bool) []tui.Item {
	items := make([]tui.Item, 0, len(resources))
	for _, r := range resources {
		m := r.Manifest
		label := fmt.Sprintf("%-28s %-8s %s", m.ID, m.Type, m.Category)
		if installed[m.ID] {
			label += "  (installed)"
		}
		items = append(items, tui.Item{
			ID:     m.ID,
			Label:  label,
			Search: resourceSearch(m),
		})
	}
	return items
}

func resourceSearch(m domain.Manifest) string {
	return strings.Join([]string{
		m.Name, m.Description, m.Category, string(m.Type), strings.Join(m.Tags, " "),
	}, " ")
}

// installedItems converts installed rows into picker rows.
func installedItems(rows []installedRow) []tui.Item {
	items := make([]tui.Item, 0, len(rows))
	for _, row := range rows {
		label := fmt.Sprintf("%-28s %-9s %-8s %s", row.ID, row.Version, row.Type, row.Category)
		items = append(items, tui.Item{
			ID:     row.ID,
			Label:  label,
			Search: strings.Join([]string{row.ID, row.Type, row.Category, row.Version}, " "),
		})
	}
	return items
}

// profileItems converts profiles into picker rows, matching on the fields a
// user is likely to type: id, name, description, and contained resources.
func profileItems(pmap map[string]profile.Profile, ids []string) []tui.Item {
	items := make([]tui.Item, 0, len(ids))
	for _, id := range ids {
		p := pmap[id]
		items = append(items, tui.Item{
			ID:     id,
			Label:  fmt.Sprintf("%-24s %s", id, p.Description),
			Search: strings.Join([]string{id, p.Name, p.Description, strings.Join(p.Resources, " "), strings.Join(p.FullResources, " "), strings.Join(p.Extends, " ")}, " "),
		})
	}
	return items
}

// loadProfiles reads and validates profile definitions from the resolved
// profiles directory.
func loadProfiles(cmd *cobra.Command) (map[string]profile.Profile, error) {
	a, err := currentApp(cmd)
	if err != nil {
		return nil, err
	}
	dir, explicit := resolveProfilesDir(cmd, a.CatalogDir)
	var pmap map[string]profile.Profile
	if explicit {
		pmap, err = profile.LoadRequired(dir)
	} else {
		pmap, err = profile.Load(dir)
	}
	if err != nil {
		return nil, err
	}
	if err := profile.ValidateAll(pmap); err != nil {
		return nil, err
	}
	return pmap, nil
}

// installResources merges the pick into the project config and routes it
// through the shared resolve -> preview -> confirm -> apply flow.
func installResources(cmd *cobra.Command, a *app.App, ids []string) error {
	return addResourcesAndApply(cmd, a, ids, interactiveTTY(cmd), false)
}

// removePicked previews, confirms, and applies removal of one installed
// resource, reusing the same dependency checks and plan output as `remove`.
func removePicked(cmd *cobra.Command, a *app.App, id string) error {
	cfg, err := loadConfig(a)
	if err != nil {
		return err
	}
	plan, err := prepareRemoval(cmd, a, cfg, []string{id})
	if err != nil {
		return err
	}
	choice, ok, err := runPicker(cmd, "Remove "+id+"?", "", "", "", []tui.Item{
		{ID: "apply", Label: "Remove it"},
		{ID: "cancel", Label: "Cancel"},
	})
	if err != nil {
		return err
	}
	if !ok || choice != "apply" {
		return nil
	}
	return applyRemoval(cmd, a, cfg, plan)
}

// pickProfileAction shows the Show / Install / Cancel menu for one profile.
// Install reuses installResources and the shared previewAndApply flow; a
// profile with extras also offers installing them.
func pickProfileAction(cmd *cobra.Command, pmap map[string]profile.Profile, id string) error {
	items := []tui.Item{
		{ID: "show", Label: "Show resources"},
		{ID: "install", Label: "Install profile"},
	}
	if len(pmap[id].FullResources) > 0 {
		items = append(items, tui.Item{ID: "install-full", Label: "Install profile with --full extras"})
	}
	items = append(items, tui.Item{ID: "cancel", Label: "Cancel"})
	action, ok, err := runPicker(cmd, "Profile "+id, "", "", "", items)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	switch action {
	case "show":
		printProfile(cmd, pmap[id], true)
	case "install", "install-full":
		a, err := currentApp(cmd)
		if err != nil {
			return err
		}
		ids, err := profile.Compose(pmap, []string{id}, action == "install-full")
		if err != nil {
			return err
		}
		return installResources(cmd, a, ids)
	}
	return nil
}
