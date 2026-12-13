package cli

import (
	"context"
	"errors"
	"os"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

type installedRow struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Type     string `json:"type"`
	Category string `json:"category"`
	Direct   bool   `json:"direct"`
}

func installedRows(ctx context.Context, a *app.App, cmd *cobra.Command, entries []domain.InstalledEntry) []installedRow {
	typeFilter := stringFlag(cmd, "type")
	categoryFilter := stringFlag(cmd, "category")
	typeWant := strings.TrimSuffix(typeFilter, "s")

	rows := make([]installedRow, 0, len(entries))
	for _, e := range entries {
		rType, rCategory := "-", "-"
		if r, err := a.Catalog.Get(ctx, e.ID); err == nil {
			rType = string(r.Manifest.Type)
			rCategory = r.Manifest.Category
		}
		if typeFilter != "" && rType != "-" && rType != typeWant {
			continue
		}
		if categoryFilter != "" && rCategory != "-" && rCategory != categoryFilter {
			continue
		}
		rows = append(rows, installedRow{
			ID: e.ID, Version: e.Version, Type: rType,
			Category: rCategory, Direct: e.Direct,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ID < rows[j].ID })
	return rows
}

// ensureHarnessDefaults fills empty harnesses, appends the instructions
// entrypoint adapter when requested, and drops entrypoints subsumed by another
// selected adapter (generic replaces agentsmd).
func ensureHarnessDefaults(a *app.App, harnesses []string, withAgentsMD bool) []string {
	if len(harnesses) == 0 {
		harnesses = []string{defaultHarness(a)}
	}
	if withAgentsMD {
		hasEntrypoint := false
		for _, h := range harnesses {
			if a.Registry.IsEntrypoint(h) {
				hasEntrypoint = true
				break
			}
		}
		if !hasEntrypoint {
			if name := a.Registry.DefaultEntrypoint(); name != "" {
				harnesses = append(harnesses, name)
			}
		}
	}
	return a.Registry.SubsumedBy(harnesses)
}

func normalizeProjectConfig(a *app.App, cfg *domain.ProjectConfig, withAgentsMD bool) {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	if cfg.Project == "" {
		cfg.Project = baseName(a.Root)
	}
	if cfg.Conflict == "" {
		cfg.Conflict = domain.ConflictFail
	}
	cfg.Harnesses = ensureHarnessDefaults(a, cfg.Harnesses, withAgentsMD)
	a.SetHarnesses(cfg.Harnesses)
}

// confirmApply reports whether to run the install. false with nil error means preview or cancel.
func confirmApply(cmd *cobra.Command, useTUI, assumeYes bool) (bool, error) {
	if assumeYes {
		return true, nil
	}
	if useTUI {
		in := cmd.InOrStdin().(*os.File)
		action, err := tui.SingleSelect(in, cmd.OutOrStdout(), "What do you want to do?", []tui.Item{
			{ID: "write", Label: "Write the files"},
			{ID: "preview", Label: "Preview only (nothing written)"},
			{ID: "cancel", Label: "Cancel"},
		})
		if err != nil {
			if errors.Is(err, tui.ErrAborted) {
				return false, nil
			}
			return false, err
		}
		switch action {
		case "cancel":
			return false, nil
		case "preview":
			out(cmd, "Preview only. Nothing was written.\n")
			return false, nil
		}
		return true, nil
	}
	out(cmd, "Preview only. Re-run with --yes to apply.\n")
	return false, nil
}

func previewAndApply(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, useTUI, assumeYes, shortResult bool) error {
	return previewAndApplyWithHarnesses(cmd, a, cfg, nil, useTUI, assumeYes, shortResult)
}

// previewAndApplyWithHarnesses is previewAndApply with an explicit adapter list
// for rendering. The persisted project config keeps its own harness list.
func previewAndApplyWithHarnesses(cmd *cobra.Command, a *app.App, cfg domain.ProjectConfig, renderHarnesses []string, useTUI, assumeYes, shortResult bool) error {
	installed, err := loadInstalled(a)
	if err != nil {
		return err
	}
	plan, err := a.Resolver.Resolve(cmd.Context(), selectedIDs(cfg), installed, a.Catalog)
	if err != nil {
		return err
	}
	if err := planText(cmd, a, plan); err != nil {
		return err
	}
	apply, err := confirmApply(cmd, useTUI, assumeYes)
	if err != nil || !apply {
		return err
	}
	if len(renderHarnesses) > 0 {
		a.SetHarnesses(renderHarnesses)
	} else {
		a.SetHarnesses(cfg.Harnesses)
	}
	result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
	if err != nil {
		return err
	}
	if shortResult {
		reportApply(cmd, result, "Installed %d resource(s)\n")
	} else {
		reportApply(cmd, result, "Installed %d resource(s) into %s\n", a.Root+"/"+agentsDir)
		if a.Registry.HasEntrypoint(cfg.Harnesses) {
			out(cmd, "AGENTS.md is the agent entrypoint; details live in .agents/.\n")
		}
	}
	return nil
}

func addResourcesAndApply(cmd *cobra.Command, a *app.App, newIDs []string, useTUIConfirm, assumeYes bool) error {
	return addResourcesAndApplyWithHarnesses(cmd, a, newIDs, nil, useTUIConfirm, assumeYes)
}

// addResourcesAndApplyWithHarnesses is addResourcesAndApply with an explicit
// adapter list for rendering; the saved config keeps its harnesses.
func addResourcesAndApplyWithHarnesses(cmd *cobra.Command, a *app.App, newIDs, renderHarnesses []string, useTUIConfirm, assumeYes bool) error {
	cfg, err := loadConfig(a)
	if err != nil {
		return err
	}
	normalizeProjectConfig(a, &cfg, true)
	for _, id := range newIDs {
		cfg.Resources = append(cfg.Resources, domain.SelectedResource{ID: id, Direct: true})
	}
	cfg.Resources = dedupeSelected(cfg.Resources)
	return previewAndApplyWithHarnesses(cmd, a, cfg, renderHarnesses, useTUIConfirm, assumeYes, true)
}

func runLifecycleApply(cmd *cobra.Command, a *app.App, plan domain.InstallPlan, assumeYes bool, appliedFmt string) error {
	cfg, err := loadConfig(a)
	if err != nil {
		return err
	}
	if err := planText(cmd, a, plan); err != nil {
		return err
	}
	apply, err := confirmApply(cmd, false, assumeYes)
	if err != nil || !apply {
		return err
	}
	a.SetHarnesses(cfg.Harnesses)
	result, err := a.Installer.Apply(cmd.Context(), plan, cfg)
	if err != nil {
		return err
	}
	reportApply(cmd, result, appliedFmt)
	return nil
}

// reportApply prints what an apply actually changed: resources, harness
// projections, and any conflicts handled by the policy.
func reportApply(cmd *cobra.Command, result domain.ApplyResult, appliedFmt string, args ...interface{}) {
	out(cmd, appliedFmt, append([]interface{}{result.Changed}, args...)...)
	if result.Rendered > 0 {
		out(cmd, "%d harness file(s) updated.\n", result.Rendered)
	}
	if len(result.Conflicts) > 0 {
		skipped := 0
		for _, c := range result.Conflicts {
			if c.Resolution == string(domain.ConflictSkip) {
				skipped++
			}
		}
		out(cmd, "%d conflict(s): %d skipped, %d resolved by policy.\n",
			len(result.Conflicts), skipped, len(result.Conflicts)-skipped)
		for _, c := range result.Conflicts {
			out(cmd, "  %s %s\n", c.Resolution, c.Path)
		}
	}
	for _, note := range result.Unmanaged {
		out(cmd, "  note  %s\n", note)
	}
	if result.Changed == 0 && result.Rendered == 0 && len(result.Conflicts) == 0 && len(result.Unmanaged) == 0 {
		out(cmd, "No files changed.\n")
	}
}

// defaultHarness prefers OpenCode, then any registered adapter.
func defaultHarness(a *app.App) string {
	if _, err := a.Registry.Get("opencode"); err == nil {
		return "opencode"
	}
	if names := a.Registry.Names(); len(names) > 0 {
		return names[0]
	}
	return "opencode"
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
func appendUnique(base []string, extra ...string) []string {
	seen := map[string]bool{}
	for _, id := range base {
		seen[id] = true
	}
	out := append([]string(nil), base...)
	for _, id := range extra {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func dedupeSelected(in []domain.SelectedResource) []domain.SelectedResource {
	seen := map[string]bool{}
	out := make([]domain.SelectedResource, 0, len(in))
	for _, sel := range in {
		if seen[sel.ID] {
			continue
		}
		seen[sel.ID] = true
		out = append(out, sel)
	}
	return out
}

func baseName(path string) string {
	clean := strings.TrimRight(path, "/")
	if clean == "" {
		return "."
	}
	parts := strings.Split(clean, "/")
	return parts[len(parts)-1]
}
