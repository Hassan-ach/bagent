package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/bootstrap"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

func dashboardFixture(t *testing.T) (string, func() (*cobra.Command, *app.App, *bytes.Buffer)) {
	t.Helper()
	dir := t.TempDir()
	writeCatResource(t, dir, "golang-patterns", domain.TypeSkill)
	writeCatResource(t, dir, "planner", domain.TypeAgent)
	writeCatResource(t, dir, "git-rules", domain.TypeRule)
	files := map[string]string{
		"catalog/facets.yaml":   "languages:\n  go: [golang-patterns]\nstrategies:\n  tdd: [planner]\n",
		"catalog/baseline.yaml": "resources: [git-rules]\n",
		"go.mod":                "module demo\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, func() (*cobra.Command, *app.App, *bytes.Buffer) {
		a, err := app.New(dir, filepath.Join(dir, "catalog"), bootstrap.Adapters()...)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		cmd := &cobra.Command{}
		cmd.SetOut(&buf)
		cmd.SetContext(context.Background())
		return cmd, a, &buf
	}
}

func TestBareCommandPrintsHelpWithoutTerminal(t *testing.T) {
	for _, args := range [][]string{nil, {"--no-tui"}, {"--catalog", "/does/not/exist"}} {
		got, err := runCLI(t, t.TempDir(), args...)
		if err != nil || !strings.Contains(got, "Available Commands") {
			t.Errorf("%v: err=%v output=%q", args, err, got)
		}
	}
	if _, err := runCLI(t, t.TempDir(), "nope"); err == nil {
		t.Error("unknown commands must still fail")
	}
}

func TestDashboardDataFirstRun(t *testing.T) {
	_, open := dashboardFixture(t)
	cmd, a, _ := open()
	data, err := dashboardData(cmd, a)
	if err != nil {
		t.Fatal(err)
	}
	if data.Initialized || len(data.Resources) != 3 || !data.Languages[0].On || data.Languages[0].Locked {
		t.Fatalf("data = %+v", data)
	}
	var names []string
	support := map[string]tui.Harness{}
	for _, h := range data.Harnesses {
		names = append(names, h.Name)
		support[h.Name] = h
	}
	if !reflect.DeepEqual(names, harnessOrder) {
		t.Fatalf("harnesses = %v", names)
	}
	if support["cursor"].Support["agent"] != tui.SupportNone || support["cursor"].Support["skill"] != tui.SupportDegraded || support["claude"].Support["agent"] != tui.SupportNative {
		t.Fatalf("support = %+v", support)
	}
	for _, c := range [][4]string{
		{"claude", "skill", "x", ".claude/skills/x/SKILL.md"}, {"claude", "agent", "x", ".claude/agents/x.md"},
		{"codex", "skill", "x", "AGENTS.md"}, {"cursor", "rule", "x", ".cursor/rules/x.mdc"},
		{"codex", "automation", "x", "harness config, mcp_servers"}, {"cursor", "automation", "x", ".cursor/mcp.json, mcpServers"},
	} {
		if got := support[c[0]].Target(c[1], c[2]); got != c[3] {
			t.Errorf("%s %s = %q, want %q", c[0], c[1], got, c[3])
		}
	}
	if got := data.Search("planner"); len(got) != 1 || got[0] != "planner" {
		t.Errorf("search = %v", got)
	}
	plan, err := data.Plan([]string{"planner"})
	if err != nil || len(plan) != 1 || plan[0].Kind != "add" {
		t.Errorf("plan = %v, %v", plan, err)
	}
	if _, err := data.Plan([]string{"missing"}); err == nil {
		t.Error("unknown IDs must fail the plan")
	}
}

func TestDashboardApplyThenExtendThenSync(t *testing.T) {
	dir, open := dashboardFixture(t)
	cmd, a, buf := open()
	if err := applyDashboard(cmd, a, tui.Result{}); err != nil || buf.Len() != 0 {
		t.Fatalf("quitting must do nothing: %v %q", err, buf)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
		t.Fatal("quitting must not write")
	}
	err := applyDashboard(cmd, a, tui.Result{Action: tui.ActionApply, IDs: []string{"golang-patterns", "git-rules"}, Languages: []string{"go"}, Harnesses: []string{"cursor"}})
	if err != nil {
		t.Fatal(err)
	}
	// The harness the user did not pick must not sneak in through defaults.
	if _, err := os.Stat(filepath.Join(dir, ".opencode")); !os.IsNotExist(err) {
		t.Fatal("unselected harness was rendered")
	}
	config := filepath.Join(dir, ".agents", "config.yaml")
	raw, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(strings.Replace(string(raw), "conflict_policy: fail", "conflict_policy: backup", 1)), 0o644); err != nil {
		t.Fatal(err)
	}

	cmd, a, _ = open()
	data, err := dashboardData(cmd, a)
	if err != nil {
		t.Fatal(err)
	}
	if !data.Initialized || !data.Languages[0].Locked || data.Conflict != "backup" {
		t.Fatalf("data = %+v", data)
	}
	if err := applyDashboard(cmd, a, tui.Result{Action: tui.ActionApply, IDs: []string{"planner"}, Harnesses: []string{"cursor", "claude"}}); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(a)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Conflict != domain.ConflictBackup || len(cfg.Resources) != 3 || !reflect.DeepEqual(cfg.Languages, []string{"go"}) || !slices.Contains(cfg.Harnesses, "claude") || !slices.Contains(cfg.Harnesses, "cursor") {
		t.Fatalf("extending must keep the existing config: %+v", cfg)
	}

	lost := filepath.Join(dir, ".agents", "agents", "planner", "planner.md")
	if err := os.Remove(lost); err != nil {
		t.Fatal(err)
	}
	cmd, a, _ = open()
	if data, err = dashboardData(cmd, a); err != nil {
		t.Fatal(err)
	}
	problems, err := data.Check()
	if err != nil || len(problems) != 1 || problems[0].Kind != "missing-file" {
		t.Fatalf("problems = %v, %v", problems, err)
	}
	if err := applyDashboard(cmd, a, tui.Result{Action: tui.ActionSync}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(lost); err != nil {
		t.Fatal("sync must restore the missing file")
	}
}

func TestDashboardDataEmptyCatalog(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "catalog"), 0o755); err != nil {
		t.Fatal(err)
	}
	a, err := app.New(dir, filepath.Join(dir, "catalog"), bootstrap.Adapters()...)
	if err != nil {
		t.Fatal(err)
	}
	cmd := &cobra.Command{}
	cmd.SetContext(context.Background())
	data, err := dashboardData(cmd, a)
	if err != nil || !strings.Contains(data.Note, "set-catalog") {
		t.Fatalf("note = %q, %v", data.Note, err)
	}
}

func TestDashboardCreatesProfile(t *testing.T) {
	dir, open := dashboardFixture(t)
	cmd, a, buf := open()
	first := tui.NewProfile{ID: "core", Name: "Core", Resources: []string{"git-rules"}}
	second := tui.NewProfile{ID: "go", Name: "Go", Extends: []string{"core"}, Resources: []string{"golang-patterns"}}
	for _, p := range []tui.NewProfile{first, second} {
		if err := applyDashboard(cmd, a, tui.Result{Action: tui.ActionProfile, Profile: p}); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(buf.String(), "init --profile go") {
		t.Fatalf("output %q", buf)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); !os.IsNotExist(err) {
		t.Fatal("creating a profile must not touch the project")
	}
	data, err := dashboardData(cmd, a)
	if err != nil || data.ProfilesErr != nil || len(data.Profiles) != 2 || len(data.Profiles[1].IDs) != 2 {
		t.Fatalf("profiles = %+v, %v, %v", data.Profiles, data.ProfilesErr, err)
	}
	if err := applyDashboard(cmd, a, tui.Result{Action: tui.ActionProfile, Profile: first}); err == nil {
		t.Fatal("an existing profile must not be replaced")
	}
	if err := os.WriteFile(filepath.Join(dir, "catalog", "profiles", "bad.yaml"), []byte("nope: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, err = dashboardData(cmd, a); err != nil || data.ProfilesErr == nil {
		t.Fatalf("a broken profile must not block the dashboard: %v, %v", err, data.ProfilesErr)
	}
}
