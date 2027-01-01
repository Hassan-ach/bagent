package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"

	"github.com/Hassan-ach/bagent/internal/adapters"
	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/detect"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/logging"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/profile"
	"github.com/Hassan-ach/bagent/internal/setup"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

// harnessOrder is the display order; other adapters follow alphabetically.
var harnessOrder = []string{"opencode", "claude", "codex", "cursor", "gemini"}

// dashboardEnabled reports whether a bare `bagent` opens the dashboard.
// Everything else (pipes, --json, --no-tui, dumb terminals) keeps the help.
func dashboardEnabled(cmd *cobra.Command) bool {
	if boolFlag(cmd, "json") || boolFlag(cmd, "no-tui") || os.Getenv("TERM") == "dumb" {
		return false
	}
	in, ok := cmd.InOrStdin().(*os.File)
	if !ok {
		return false
	}
	out, ok := cmd.OutOrStdout().(*os.File)
	return ok && tui.IsTerminal(in) && tui.IsTerminal(out)
}

func runDashboard(cmd *cobra.Command) error {
	a, err := currentApp(cmd)
	if err != nil {
		return err
	}
	session := tui.NewSession(cmd.InOrStdin().(*os.File), cmd.OutOrStdout().(*os.File))
	for {
		// Reload every time: the previous round may have changed the project.
		data, err := dashboardData(cmd, a)
		if err != nil {
			return err
		}
		res, err := session.Run(tui.NewDashboard(data), tui.DetectTheme())
		if err != nil || res.Action == tui.ActionQuit {
			return err
		}
		if err := applyDashboard(cmd, a, res); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "%s: %v\n", AppName, err)
		}
		again, err := session.Again()
		if err != nil || !again {
			return err
		}
	}
}

func workspaceExists(a *app.App) (bool, error) {
	_, err := os.Stat(filepath.Join(a.Root, agentsDir, manifest.ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

func dashboardData(cmd *cobra.Command, a *app.App) (tui.Data, error) {
	ctx := cmd.Context()
	data := tui.Data{Project: projectName(a.Root)}
	var err error
	if data.Initialized, err = workspaceExists(a); err != nil {
		return data, err
	}
	cfg, err := loadConfig(a)
	if err != nil {
		return data, err
	}
	data.Conflict = string(cfg.Conflict)

	entries, err := loadInstalled(a)
	if err != nil {
		return data, err
	}
	installed := map[string]bool{}
	for _, e := range entries {
		installed[e.ID] = true
	}
	resources, err := a.Catalog.List(ctx, domain.ListFilter{})
	if err != nil {
		return data, err
	}
	for _, r := range resources {
		m := r.Manifest
		data.Resources = append(data.Resources, tui.Resource{
			ID: m.ID, Type: string(m.Type), Category: m.Category, Version: m.Version,
			Description: m.Description, Installed: installed[m.ID],
		})
	}
	switch {
	case len(resources) == 0:
		data.Note = "The catalog is empty. Run: bagent config set-catalog <path>"
	case a.AgentsOnly:
		data.Note = "install.agents_only is on: harness folders are not written."
	}

	if err := dashboardFacets(a, cfg, &data); err != nil {
		return data, err
	}
	for _, name := range orderedHarnesses(a) {
		adapter, err := a.Registry.Get(name)
		if err != nil {
			return data, err
		}
		h := dashboardHarness(adapter)
		h.Configured = data.Initialized && slices.Contains(cfg.Harnesses, name)
		tool := detect.FindTool(name)
		h.Missing, h.Setup = !tool.Installed, tool.Setup
		data.Harnesses = append(data.Harnesses, h)
	}
	dashboardProfiles(cmd, a, &data)
	data.Suggested = suggestedHarness(a)

	data.Search = func(q string) []string {
		found, err := a.Catalog.Search(ctx, domain.Query{Text: q})
		if err != nil {
			a.Log.Warn("dashboard search failed", logging.Attr("error", err.Error()))
			return nil
		}
		ids := make([]string, 0, len(found))
		for _, r := range found {
			ids = append(ids, r.Resource.Manifest.ID)
		}
		return ids
	}
	data.Plan = func(ids []string) ([]tui.PlanLine, error) {
		plan, err := a.Resolver.Resolve(ctx, appendUnique(selectedIDs(cfg), ids...), entries, a.Catalog)
		if err != nil {
			return nil, err
		}
		var lines []tui.PlanLine
		for _, action := range plan.Actions {
			if action.Kind != domain.ActionKeep {
				lines = append(lines, tui.PlanLine{Kind: string(action.Kind), ID: action.ID, Version: action.To})
			}
		}
		return lines, nil
	}
	data.Check = func() ([]tui.Problem, error) {
		issues, err := a.Lifecycle.Doctor(ctx, cfg.Harnesses)
		if err != nil {
			return nil, err
		}
		problems := make([]tui.Problem, 0, len(issues))
		for _, i := range issues {
			problems = append(problems, tui.Problem{Kind: string(i.Kind), ID: i.ID, Path: i.Path, Message: i.Message})
		}
		return problems, nil
	}
	return data, nil
}

// dashboardProfiles keeps a broken profile from blocking the other screens.
func dashboardProfiles(cmd *cobra.Command, a *app.App, data *tui.Data) {
	data.ProfilesDir, _ = resolveProfilesDir(cmd, a.CatalogDir)
	pmap, err := loadAppProfiles(cmd, a)
	if err != nil {
		data.ProfilesErr = err
		return
	}
	ids := make([]string, 0, len(pmap))
	for id := range pmap {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := pmap[id]
		all, err := profile.Compose(pmap, []string{id}, false)
		if err != nil {
			data.Profiles, data.ProfilesErr = nil, err
			return
		}
		data.Profiles = append(data.Profiles, tui.Profile{
			ID: p.ID, Name: p.Name, Description: p.Description, Extends: p.Extends, IDs: all,
		})
	}
}

func createProfile(cmd *cobra.Command, a *app.App, n tui.NewProfile) error {
	pmap, err := loadAppProfiles(cmd, a)
	if err != nil {
		return err
	}
	dir, _ := resolveProfilesDir(cmd, a.CatalogDir)
	path, err := profile.Create(dir, profile.Profile{
		ID: n.ID, Name: n.Name, Description: n.Description, Extends: n.Extends, Resources: n.Resources,
	}, pmap)
	if err != nil {
		return err
	}
	a.Log.Info("profile created", logging.Op("dashboard"), logging.Path(path))
	out(cmd, "Created profile %s in %s\nInstall it in a project with: %s init --profile %s\n", n.ID, path, AppName, n.ID)
	return nil
}

// dashboardFacets loads the pickers. On first run the detected languages are
// preselected; afterwards the configured facets are shown as already applied.
func dashboardFacets(a *app.App, cfg domain.ProjectConfig, data *tui.Data) error {
	facets, err := setup.LoadFacets(filepath.Join(a.CatalogDir, "facets.yaml"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	baseline, err := setup.LoadBaseline(filepath.Join(a.CatalogDir, "baseline.yaml"))
	if err != nil {
		return err
	}
	data.Baseline = baseline.Resources
	detected := map[string]bool{}
	if !data.Initialized {
		recs, err := detect.Detect(a.Root)
		if err != nil {
			return err
		}
		for _, r := range recs {
			detected[r.Language] = true
		}
	}
	for _, name := range facets.LanguageNames() {
		data.Languages = append(data.Languages, tui.Facet{
			Name: name, IDs: facets.Languages[name], On: detected[name],
			Locked: slices.Contains(cfg.Languages, name),
		})
	}
	for _, name := range facets.StrategyNames() {
		data.Strategies = append(data.Strategies, tui.Facet{
			Name: name, IDs: facets.Strategies[name],
			Locked: slices.Contains(cfg.Strategies, name),
		})
	}
	return nil
}

// orderedHarnesses hides the shared AGENTS.md adapter, which is added on its
// own whenever a project needs an entrypoint.
func orderedHarnesses(a *app.App) []string {
	names := a.Registry.Names()
	var out []string
	for _, name := range harnessOrder {
		if slices.Contains(names, name) {
			out = append(out, name)
		}
	}
	for _, name := range names {
		if name != "agentsmd" {
			out = appendUnique(out, name)
		}
	}
	return out
}

// dashboardHarness translates an adapter's declared layout, so the interface
// shows the same support rules the installer applies.
func dashboardHarness(adapter domain.Adapter) tui.Harness {
	layout := adapters.LayoutOf(adapter)
	h := tui.Harness{Name: adapter.Name(), Support: map[string]tui.Support{}}
	for _, p := range layout.Placements {
		switch {
		case !layout.Supports(p.Type):
		case p.Strategy == domain.StrategyDegraded:
			h.Support[string(p.Type)] = tui.SupportDegraded
		default:
			h.Support[string(p.Type)] = tui.SupportNative
		}
	}
	h.Target = func(typ, id string) string {
		p, ok := layout.For(domain.ResourceType(typ))
		if !ok {
			return ""
		}
		switch p.Form {
		case domain.FormDir:
			return path.Join(p.Dir, id, p.File)
		case domain.FormFile:
			return path.Join(p.Dir, id+p.Ext)
		case domain.FormInstructions:
			if len(layout.Instructions) > 0 {
				return layout.Instructions[0]
			}
		}
		if layout.ConfigFile == "" {
			return "harness config, " + p.ConfigKey
		}
		return layout.ConfigFile + ", " + p.ConfigKey
	}
	return h
}

// applyDashboard runs the chosen action through the same code paths as the
// add and sync commands.
func applyDashboard(cmd *cobra.Command, a *app.App, res tui.Result) error {
	switch res.Action {
	case tui.ActionProfile:
		return createProfile(cmd, a, res.Profile)
	case tui.ActionSync:
		plan, err := a.Lifecycle.SyncPlan(cmd.Context())
		if err != nil {
			return err
		}
		return runLifecycleApply(cmd, a, plan, true, "Synchronized %d resource(s)\n")
	case tui.ActionApply:
		initialized, err := workspaceExists(a)
		if err != nil {
			return err
		}
		cfg, err := loadConfig(a)
		if err != nil {
			return err
		}
		added := res.Harnesses
		if initialized {
			added = slices.DeleteFunc(slices.Clone(added), func(name string) bool { return slices.Contains(cfg.Harnesses, name) })
			cfg.Harnesses = appendUnique(cfg.Harnesses, res.Harnesses...)
		} else {
			cfg.Harnesses = appendUnique(nil, res.Harnesses...)
		}
		normalizeProjectConfig(a, &cfg, true)
		cfg.Languages = appendUnique(cfg.Languages, res.Languages...)
		cfg.Strategies = appendUnique(cfg.Strategies, res.Strategies...)
		for _, id := range res.IDs {
			cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
		}
		cfg.Resources = dedupeSelected(cfg.Resources)
		a.Log.Info("dashboard applying plan", logging.Op("dashboard"), logging.Path(a.Root),
			logging.Attr("resources", res.IDs), logging.Attr("harnesses", cfg.Harnesses))
		if err := previewAndApply(cmd, a, cfg, false, true, false); err != nil {
			return err
		}
		remindMissingTools(cmd, added)
	}
	return nil
}

// remindMissingTools tells how to get the programs the project is ready for.
func remindMissingTools(cmd *cobra.Command, harnesses []string) {
	for _, name := range harnesses {
		if tool := detect.FindTool(name); !tool.Installed {
			out(cmd, "%s is not installed on this computer. Get it: %s\n", name, tool.Setup)
		}
	}
}

// suggestedHarness prefers a program that is on this computer.
func suggestedHarness(a *app.App) string {
	for _, name := range orderedHarnesses(a) {
		if detect.FindTool(name).Installed {
			return name
		}
	}
	return defaultHarness(a)
}

func projectName(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return baseName(root)
	}
	return filepath.Base(abs)
}
