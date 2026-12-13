package fetch

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func newRunRepo(t *testing.T) string {
	t.Helper()
	skipWithoutGit(t)
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeRepoFile(t, dir, "skills/foo/SKILL.md", "---\nname: foo\ndescription: Foo\n---\n# foo\n")
	writeRepoFile(t, dir, "agents/reviewer.md", "---\nname: reviewer\ndescription: Reviewer\n---\n# reviewer\n")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func runOptions(t *testing.T, repo string) RunOptions {
	t.Helper()
	return RunOptions{URL: "file://" + repo, CacheDir: t.TempDir(), CatalogDir: t.TempDir()}
}

func TestRunCLIJSONListsFindings(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.JSON = true
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.ListOnly || len(res.Findings) == 0 {
		t.Fatalf("result = %+v", res)
	}
	if res.Report.Written != nil {
		t.Fatalf("JSON list should not import: %+v", res.Report)
	}
}

func TestRunCLICatalogDestination(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Yes, opts.To = true, "catalog"
	opts.ChooseCategory = func() (string, error) { return "custom", nil }
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Dest != "catalog" || len(res.Report.Written) == 0 {
		t.Fatalf("result = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(opts.CatalogDir, "custom")); err != nil {
		t.Fatalf("category not written: %v", err)
	}
}

func TestRunCLICatalogCategoryCancel(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Yes, opts.To = true, "catalog"
	opts.ChooseCategory = func() (string, error) { return "", nil }
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Dest != "cancel" {
		t.Fatalf("dest = %q, want cancel", res.Dest)
	}
}

func TestRunCLIPreviewDestination(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.To = "catalog"
	opts.Pick = func(findings []Finding) ([]Finding, string, error) {
		return findings, "preview", nil
	}
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || res.TempDir == "" || res.InstallCatalog != "" {
		t.Fatalf("result = %+v", res)
	}
	defer os.RemoveAll(res.TempDir)
	if len(res.Report.Written) == 0 {
		t.Fatalf("preview report = %+v", res.Report)
	}
	entries, err := os.ReadDir(opts.CatalogDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("preview wrote to the catalog: %v, %v", entries, err)
	}
}

func TestRunCLIProjectDestination(t *testing.T) {
	project := t.TempDir()
	opts := runOptions(t, newRunRepo(t))
	opts.Yes, opts.To = true, "project"
	opts.Workspace, opts.ProjectRoot = true, project
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.TempDir != "" {
		t.Fatalf("project import must not use a temp dir: %q", res.TempDir)
	}
	want := filepath.Join(project, ".agents")
	if res.InstallCatalog != want || len(res.Report.Written) == 0 {
		t.Fatalf("result = %+v, want install catalog %s", res, want)
	}
	if _, err := os.Stat(res.InstallCatalog); err != nil {
		t.Fatalf("project-local catalog missing: %v", err)
	}
}

func TestRunCLIProjectRequiresWorkspace(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Yes, opts.To = true, "project"
	opts.ProjectRoot = t.TempDir()
	if _, err := RunCLI(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "not a bagent workspace") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunCLIPickCancel(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.To = "catalog"
	opts.Pick = func(findings []Finding) ([]Finding, string, error) {
		return findings[:1], "cancel", nil
	}
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if res.Dest != "cancel" || res.Selected != 1 {
		t.Fatalf("result = %+v", res)
	}
}

func TestRunCLIPrompt(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Prompt = func(findings []Finding, _ string) ([]Finding, string, error) {
		return findings[:1], "preview", nil
	}
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(res.TempDir)
	if res.Dest != "preview" || !res.DryRun || res.Selected != 1 {
		t.Fatalf("result = %+v", res)
	}
}

func TestRunCLIErrors(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.To = "bogus"
	if _, err := RunCLI(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "invalid --to") {
		t.Fatalf("err = %v", err)
	}
	opts = runOptions(t, newRunRepo(t))
	if _, err := RunCLI(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "no selection mode") {
		t.Fatalf("err = %v", err)
	}
	opts = runOptions(t, newRunRepo(t))
	opts.Yes = true
	opts.To = "catalog"
	opts.CatalogDir = ""
	if _, err := RunCLI(context.Background(), opts); err == nil {
		t.Fatal("expected an error for a missing catalog directory")
	}
}

func TestParseSelection(t *testing.T) {
	findings := []Finding{{Path: "a"}, {Path: "b"}, {Path: "c"}, {Path: "d"}}
	cases := map[string][]string{
		"":        nil,
		"all":     {"a", "b", "c", "d"},
		"2,4":     {"b", "d"},
		"1-3":     {"a", "b", "c"},
		"1,3-4":   {"a", "c", "d"},
		" 2 , 3 ": {"b", "c"},
	}
	for input, want := range cases {
		got, err := ParseSelection(input, findings)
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
		if _, err := ParseSelection(bad, findings); err == nil {
			t.Errorf("parse %q expected an error", bad)
		}
	}
}

func TestValidateCategory(t *testing.T) {
	for raw, want := range map[string]string{
		"general":       "general",
		" rules/vue ":   "rules/vue",
		"a//b/":         "a/b",
		"./engineering": "engineering",
	} {
		got, err := ValidateCategory(raw)
		if err != nil || got != want {
			t.Errorf("ValidateCategory(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "/abs", "../escape", "a/../../b", "."} {
		if _, err := ValidateCategory(raw); err == nil {
			t.Errorf("ValidateCategory(%q) expected an error", raw)
		}
	}
}

func TestParseTypes(t *testing.T) {
	got, err := ParseTypes([]string{"skill", "agents,rules", "skill"})
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.ResourceType{domain.TypeSkill, domain.TypeAgent, domain.TypeRule}
	if len(got) != len(want) {
		t.Fatalf("types = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("types = %v, want %v", got, want)
		}
	}
	if _, err := ParseTypes([]string{"nonsense"}); err == nil {
		t.Fatal("invalid type should error")
	}
}

func TestRunCLIFiltersSelectedTypes(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Yes, opts.To = true, "catalog"
	opts.Types = []domain.ResourceType{domain.TypeSkill}
	res, err := RunCLI(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) == 0 {
		t.Fatal("no findings")
	}
	for _, f := range res.Findings {
		if f.Type != domain.TypeSkill {
			t.Fatalf("finding of type %s slipped through: %+v", f.Type, f)
		}
	}
	if len(res.Report.Written) != 1 || res.Report.Written[0].ID != "foo" {
		t.Fatalf("written = %+v, want only foo", res.Report.Written)
	}
}

func TestRunCLITypeFilterNoMatch(t *testing.T) {
	opts := runOptions(t, newRunRepo(t))
	opts.Yes = true
	opts.Types = []domain.ResourceType{domain.TypeAutomation}
	if _, err := RunCLI(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "no importable resources of type") {
		t.Fatalf("err = %v", err)
	}
}
