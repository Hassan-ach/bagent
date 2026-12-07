package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/adapters/opencode"
	"github.com/Hassan-ach/bagent/internal/config"
	"github.com/Hassan-ach/bagent/internal/domain"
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
	if _, err := os.Stat(filepath.Join(projectDir, "catalog")); !os.IsNotExist(err) {
		t.Fatalf("project catalog should not be created: %v", err)
	}
	agentsMD, err := os.ReadFile(filepath.Join(projectDir, "AGENTS.md"))
	if err != nil || !strings.Contains(string(agentsMD), "foo") {
		t.Fatalf("AGENTS.md was not regenerated: %q, %v", agentsMD, err)
	}
}

func TestFetchCommandCatalogCategory(t *testing.T) {
	repo := newFetchGitRepo(t)
	projectDir, catalogDir := t.TempDir(), t.TempDir()
	out, err := runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--yes", "--category", "custom-cat")
	if err != nil {
		t.Fatalf("fetch: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(catalogDir, "custom-cat")); err != nil {
		t.Fatalf("category directory missing: %v", err)
	}
	var outside []string
	_ = filepath.WalkDir(catalogDir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == "manifest.yaml" {
			rel, _ := filepath.Rel(catalogDir, p)
			if !strings.HasPrefix(filepath.ToSlash(rel), "custom-cat/") {
				outside = append(outside, rel)
			}
		}
		return nil
	})
	if len(outside) > 0 {
		t.Fatalf("resources outside the chosen category: %v", outside)
	}
}

func writeCatalogResourceAt(t *testing.T, catalogDir, id string, typ domain.ResourceType) {
	t.Helper()
	dir := filepath.Join(catalogDir, "general", typ.Plural(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "SKILL.md"
	data := "id: " + id + "\nname: " + id + "\nversion: 0.1.0\ntype: " + string(typ) +
		"\ncategory: general\ndescription: test " + id + "\nfiles:\n  - " + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, body), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestFetchCommandProjectInstallWithExistingResources reproduces the bug where
// adapter rendering could not resolve already-installed resources.
func TestFetchCommandProjectInstallWithExistingResources(t *testing.T) {
	repo := newFetchGitRepo(t)
	projectDir, catalogDir := t.TempDir(), t.TempDir()
	writeCatalogResourceAt(t, catalogDir, "existing", domain.TypeSkill)
	out, err := runCLI(t, projectDir, "init", "--resource", "existing", "--harness", "stub", "--yes", "--no-detect", "--catalog", catalogDir)
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	out, err = runCLI(t, projectDir, "fetch", "file://"+repo, "--catalog", catalogDir, "--yes", "--to", "project")
	if err != nil {
		t.Fatalf("fetch: %q, %v", out, err)
	}
	for _, rel := range []string{
		".agents/skills/existing/SKILL.md",
		".agents/skills/foo/SKILL.md",
		"AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(projectDir, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(projectDir, "catalog")); !os.IsNotExist(err) {
		t.Fatalf("project catalog should not be created: %v", err)
	}
}

func TestFetchCommandAgentsOnlySetting(t *testing.T) {
	repo := newFetchGitRepo(t)
	for _, tt := range []struct {
		name         string
		agentsOnly   bool
		wantOpencode bool
	}{
		{"default renders harness projections", false, true},
		{"agents only skips harness projections", true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			projectDir, catalogDir := t.TempDir(), t.TempDir()
			if err := os.MkdirAll(filepath.Join(projectDir, ".agents"), 0o755); err != nil {
				t.Fatal(err)
			}
			projectCfg := "version: 1\nproject: test\nresources: []\nharnesses: [opencode, agentsmd]\nconflict_policy: fail\n"
			if err := os.WriteFile(filepath.Join(projectDir, ".agents", "config.yaml"), []byte(projectCfg), 0o644); err != nil {
				t.Fatal(err)
			}
			cfgPath := filepath.Join(t.TempDir(), "config.yaml")
			if tt.agentsOnly {
				if err := config.Save(cfgPath, config.Config{Version: 1, Install: config.InstallConfig{AgentsOnly: true}}); err != nil {
					t.Fatal(err)
				}
			}
			var stdout, stderr bytes.Buffer
			err := Run([]string{
				"--dir", projectDir, "--catalog", catalogDir, "--config", cfgPath,
				"fetch", "file://" + repo, "--yes", "--to", "project",
			}, &stdout, &stderr, stubAdapter{}, agentsmd.New(), opencode.New())
			if err != nil {
				t.Fatalf("fetch: %v\n%s%s", err, stdout.String(), stderr.String())
			}
			if _, err := os.Stat(filepath.Join(projectDir, ".agents", "skills", "foo", "SKILL.md")); err != nil {
				t.Fatalf("skill not installed: %v", err)
			}
			if _, err := os.Stat(filepath.Join(projectDir, "AGENTS.md")); err != nil {
				t.Fatalf("AGENTS.md missing: %v", err)
			}
			_, statErr := os.Stat(filepath.Join(projectDir, ".opencode"))
			if tt.wantOpencode && statErr != nil {
				t.Fatalf("expected an .opencode projection: %v", statErr)
			}
			if !tt.wantOpencode && !os.IsNotExist(statErr) {
				t.Fatalf("unexpected .opencode projection: %v", statErr)
			}
			saved, err := os.ReadFile(filepath.Join(projectDir, ".agents", "config.yaml"))
			if err != nil || !strings.Contains(string(saved), "opencode") {
				t.Fatalf("project harnesses were overwritten: %q, %v", saved, err)
			}
		})
	}
}

func TestValidateCategory(t *testing.T) {
	for raw, want := range map[string]string{
		"general":       "general",
		" rules/vue ":   "rules/vue",
		"a//b/":         "a/b",
		"./engineering": "engineering",
	} {
		got, err := fetch.ValidateCategory(raw)
		if err != nil || got != want {
			t.Errorf("fetch.ValidateCategory(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "/abs", "../escape", "a/../../b", "."} {
		if _, err := fetch.ValidateCategory(raw); err == nil {
			t.Errorf("fetch.ValidateCategory(%q) expected an error", raw)
		}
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
		got, err := fetch.ParseSelection(input, findings)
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
		if _, err := fetch.ParseSelection(bad, findings); err == nil {
			t.Errorf("parse %q expected an error", bad)
		}
	}
}
