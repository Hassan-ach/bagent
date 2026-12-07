package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/bagi/bagent/internal/app"
	"github.com/bagi/bagent/internal/domain"
	"github.com/bagi/bagent/internal/profile"
	"github.com/bagi/bagent/internal/tui"
	"github.com/spf13/cobra"
)

const (
	pickerPrompt   = "search> "
	pickerControls = "type to filter · ↑/↓ scroll · enter select · esc cancel"
)

// profileListQuery returns the table-filter or picker seed query for profile list.
func profileListQuery(cmd *cobra.Command) string {
	q, searchOn := searchFlag(cmd)
	if searchOn {
		return q
	}
	if !pickerEnabled(cmd) {
		return strings.TrimSpace(stringFlag(cmd, "search"))
	}
	return ""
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

// installedItems converts the rows built by `list` into picker rows, keeping
// the same id/version/type/category display and match fields.
func installedItems(rows []map[string]interface{}) []tui.Item {
	items := make([]tui.Item, 0, len(rows))
	for _, row := range rows {
		id := fmt.Sprint(row["id"])
		version := fmt.Sprint(row["version"])
		typ := fmt.Sprint(row["type"])
		category := fmt.Sprint(row["category"])
		label := fmt.Sprintf("%-28s %-9s %-8s %s", id, version, typ, category)
		items = append(items, tui.Item{
			ID:     id,
			Label:  label,
			Search: strings.Join([]string{id, typ, category, version}, " "),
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
			Search: strings.Join([]string{id, p.Name, p.Description, strings.Join(p.Resources, " "), strings.Join(p.Extends, " ")}, " "),
		})
	}
	return items
}

// loadProfiles reads profile definitions from the resolved profiles directory.
func loadProfiles(cmd *cobra.Command) (map[string]profile.Profile, error) {
	a, err := currentApp(cmd)
	if err != nil {
		return nil, err
	}
	dir, explicit := resolveProfilesDir(cmd, a.CatalogDir)
	if explicit {
		return profile.LoadRequired(dir)
	}
	return profile.Load(dir)
}

// installResources merges the pick into the project config and routes it
// through the shared resolve -> preview -> confirm -> apply flow.
func installResources(cmd *cobra.Command, a *app.App, ids []string) error {
	cfg, err := loadConfig(a)
	if err != nil {
		return err
	}
	cfg.Version = 1
	if cfg.Project == "" {
		cfg.Project = baseName(a.Root)
	}
	if cfg.Conflict == "" {
		cfg.Conflict = domain.ConflictFail
	}
	harnesses := cfg.Harnesses
	if len(harnesses) == 0 {
		harnesses = []string{"opencode"}
	}
	if !containsString(harnesses, "agentsmd") && !containsString(harnesses, "generic") {
		harnesses = append(harnesses, "agentsmd")
	}
	cfg.Harnesses = harnesses
	a.SetHarnesses(harnesses)
	for _, id := range ids {
		cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
	}
	cfg.Resources = dedupeSelected(cfg.Resources)
	return previewAndApply(cmd, a, ids, cfg, interactiveTTY(cmd), false)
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
	return applyRemoval(cmd, a, cfg, []string{id}, plan)
}

// showProfile prints one profile the same way `profile show` does.
func showProfile(cmd *cobra.Command, pmap map[string]profile.Profile, id string) {
	p := pmap[id]
	out(cmd, "%s: %s\n", p.Name, p.Description)
	for _, resource := range p.Resources {
		out(cmd, "  %s\n", resource)
	}
}

// pickProfileAction shows the Show / Install / Cancel menu for one profile.
// Install reuses installResources and the shared previewAndApply flow.
func pickProfileAction(cmd *cobra.Command, pmap map[string]profile.Profile, id string) error {
	action, ok, err := runPicker(cmd, "Profile "+id, "", "", "", []tui.Item{
		{ID: "show", Label: "Show resources"},
		{ID: "install", Label: "Install profile"},
		{ID: "cancel", Label: "Cancel"},
	})
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	switch action {
	case "show":
		showProfile(cmd, pmap, id)
	case "install":
		a, err := currentApp(cmd)
		if err != nil {
			return err
		}
		ids, err := profile.Compose(pmap, []string{id})
		if err != nil {
			return err
		}
		return installResources(cmd, a, ids)
	}
	return nil
}
