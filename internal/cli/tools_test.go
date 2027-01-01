package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/app"
	"github.com/Hassan-ach/bagent/internal/tui"
	"github.com/spf13/cobra"
)

// onlyTool leaves one harness program on this computer.
func onlyTool(t *testing.T, name string) {
	t.Helper()
	bin, home := t.TempDir(), t.TempDir()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(bin, name), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

func openDashboard(t *testing.T) (*cobra.Command, *app.App, *bytes.Buffer) {
	t.Helper()
	_, open := dashboardFixture(t)
	return open()
}

func TestDashboardMarksMissingTools(t *testing.T) {
	onlyTool(t, "codex")
	cmd, a, output := openDashboard(t)
	data, err := dashboardData(cmd, a)
	if err != nil {
		t.Fatal(err)
	}
	if data.Suggested != "codex" {
		t.Errorf("Suggested = %q, want the installed codex", data.Suggested)
	}
	for _, h := range data.Harnesses {
		if h.Name != "cursor" && h.Missing != (h.Name != "codex") {
			t.Errorf("%s: Missing = %v", h.Name, h.Missing)
		}
	}

	res := tui.Result{Action: tui.ActionApply, IDs: []string{"planner"}, Harnesses: []string{"codex", "gemini"}}
	if err := applyDashboard(cmd, a, res); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	if !strings.Contains(got, "gemini is not installed on this computer. Get it: npm install -g @google/gemini-cli") || strings.Contains(got, "codex is not installed") {
		t.Errorf("only the missing tool needs a reminder:\n%s", got)
	}

	output.Reset()
	res.IDs = []string{"git-rules"}
	if err := applyDashboard(cmd, a, res); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); strings.Contains(got, "is not installed") {
		t.Errorf("a harness the project already has needs no reminder:\n%s", got)
	}
}

func TestInitListsInstalledHarnessesFirst(t *testing.T) {
	onlyTool(t, "gemini")
	_, a, _ := openDashboard(t)
	items := harnessItems(a, nil)
	if items[0].ID != "gemini" || !items[0].Selected {
		t.Fatalf("first item = %+v, want gemini preselected", items[0])
	}
	for _, item := range items {
		if item.ID == "claude" && (item.Selected || item.Label != "claude (not installed)") {
			t.Errorf("claude item = %+v", item)
		}
	}
}

func TestProgramNameFollowsTheAlias(t *testing.T) {
	for arg0, want := range map[string]string{"/usr/bin/bgt": "bgt", "bgt.exe": "bgt", "./bagent": "bagent", "cli.test": "bagent"} {
		if got := programName(arg0); got != want {
			t.Errorf("programName(%q) = %q, want %q", arg0, got, want)
		}
	}
}
