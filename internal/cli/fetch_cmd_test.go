package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/fetch"
)

func newFetchGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_TERMINAL_PROMPT=0",
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("skills/foo/SKILL.md", "---\nname: foo\ndescription: Foo skill\n---\n# foo\n")
	write("agents/reviewer.md", "---\nname: reviewer\ndescription: Reviewer agent\n---\n# reviewer\n")
	write("scripts/build.sh", "#!/bin/sh\necho build\n")
	write("AGENTS.md", "# repo agents\n")
	run("add", ".")
	run("commit", "-q", "-m", "init")
	return dir
}

func TestFetchCommandYes(t *testing.T) {
	repo := newFetchGitRepo(t)
	projectDir, catalogDir := t.TempDir(), t.TempDir()
	out, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--yes")
	if err != nil {
		t.Fatalf("fetch: %q, %v", out, err)
	}
	if !strings.Contains(out, "Imported") || !strings.Contains(out, "type skill") {
		t.Fatalf("output = %q", out)
	}
	found := 0
	_ = filepath.WalkDir(catalogDir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "manifest.yaml" {
			found++
		}
		return nil
	})
	if found < 2 {
		t.Fatalf("imported %d resources, want at least 2", found)
	}
}

func TestFetchCommandJSONListsFindings(t *testing.T) {
	repo := newFetchGitRepo(t)
	out, err := runCLI(t, t.TempDir(), "fetch", "file://"+repo, "--catalog", t.TempDir(), "--json")
	if err != nil {
		t.Fatalf("fetch --json: %q, %v", out, err)
	}
	if !strings.Contains(out, `"findings"`) || !strings.Contains(out, `"kind": "skill"`) {
		t.Fatalf("json output = %q", out)
	}
	if strings.Contains(out, "repo-agents") || strings.Contains(out, "AGENTS.md") {
		t.Fatalf("AGENTS.md should not be a finding: %q", out)
	}
}

func TestFetchCommandReusesCloneCache(t *testing.T) {
	repo := newFetchGitRepo(t)
	t.Setenv("TMPDIR", t.TempDir())
	projectDir, catalogDir := t.TempDir(), t.TempDir()
	first, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--json")
	if err != nil {
		t.Fatalf("first fetch: %q, %v", first, err)
	}
	second, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--json")
	if err != nil {
		t.Fatalf("second fetch: %q, %v", second, err)
	}
	if !strings.Contains(second, `"cached": true`) {
		t.Fatalf("second fetch did not reuse the clone cache: %q", second)
	}
	third, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--json", "--refresh")
	if err != nil {
		t.Fatalf("refresh fetch: %q, %v", third, err)
	}
	if !strings.Contains(third, `"cached": false`) {
		t.Fatalf("--refresh did not re-clone: %q", third)
	}
}

func TestFetchCommandProjectRequiresWorkspace(t *testing.T) {
	repo := newFetchGitRepo(t)
	out, err := runCLI(t, t.TempDir(), "fetch", "file://"+repo, "--catalog", t.TempDir(), "--yes", "--to", "project")
	if err == nil || !strings.Contains(err.Error(), "not a bagent workspace") {
		t.Fatalf("expected a workspace error, got %q, %v", out, err)
	}
}

func TestFetchCommandProjectInstall(t *testing.T) {
	repo := newFetchGitRepo(t)
	projectDir, catalogDir := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(projectDir, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "version: 1\nproject: test\nresources: []\nharnesses: [stub]\nconflict_policy: fail\n"
	if err := os.WriteFile(filepath.Join(projectDir, ".agents", "config.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--yes", "--to", "project")
	if err != nil {
		t.Fatalf("fetch project: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(projectDir, ".agents", "skills", "foo", "SKILL.md")); err != nil {
		t.Fatalf("skill was not installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projectDir, ".agents", "agents", "reviewer", "reviewer.md")); err != nil {
		t.Fatalf("agent was not installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projectDir, "catalog")); err != nil {
		t.Fatalf("project catalog missing: %v", err)
	}
}

func TestParseFindingSelection(t *testing.T) {
	findings := []fetch.Finding{{Path: "a"}, {Path: "b"}, {Path: "c"}, {Path: "d"}}
	cases := map[string][]string{
		"":        nil,
		"all":     {"a", "b", "c", "d"},
		"2,4":     {"b", "d"},
		"1-3":     {"a", "b", "c"},
		"1,3-4":   {"a", "c", "d"},
		" 2 , 3 ": {"b", "c"},
	}
	for input, want := range cases {
		got, err := parseFindingSelection(input, findings)
		if err != nil {
			t.Fatalf("parse %q: %v", input, err)
		}
		if len(got) != len(want) {
			t.Fatalf("parse %q = %v, want %v", input, got, want)
		}
		for i := range want {
			if got[i].Path != want[i] {
				t.Fatalf("parse %q = %v, want %v", input, got, want)
			}
		}
	}
	for _, bad := range []string{"0", "5", "3-1", "x", "1-9"} {
		if _, err := parseFindingSelection(bad, findings); err == nil {
			t.Errorf("parse %q expected an error", bad)
		}
	}
}
