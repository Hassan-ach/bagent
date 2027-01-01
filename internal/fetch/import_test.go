package fetch

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/manifest"
)

func importFixture(t *testing.T) (string, ImportOptions) {
	t.Helper()
	root := t.TempDir()
	writeRepoFile(t, root, "skills/foo/SKILL.md", "---\nname: foo\ndescription: Foo\n---\n# foo\n")
	writeRepoFile(t, root, "skills/foo/asset.txt", "asset")
	writeRepoFile(t, root, "agents/reviewer.md", "---\nname: reviewer\ndescription: Reviewer\n---\n# reviewer\n")
	writeRepoFile(t, root, "commands/deploy.md", "---\nname: deploy\ndescription: Deploy\n---\n# deploy\n")
	writeRepoFile(t, root, "rules/common/style.md", "# style\n")
	writeRepoFile(t, root, "scripts/build.sh", "#!/bin/sh\necho build\n")
	writeRepoFile(t, root, "hooks/pre.sh", "#!/bin/sh\n")
	writeRepoFile(t, root, "mcp-configs/server.json", `{"mcpServers":{"local":{"command":"npx"}}}`)
	writeRepoFile(t, root, "myres/manifest.yaml", "id: myres\nname: My Res\nversion: 0.1.0\ntype: skill\ncategory: engineering\ndescription: test\nfiles:\n  - SKILL.md\n")
	writeRepoFile(t, root, "myres/SKILL.md", "# myres\n")

	findings, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	return root, ImportOptions{
		Root:       root,
		Source:     Source{Raw: "https://github.com/o/r", Host: "github.com", Owner: "o", Repo: "r"},
		Revision:   "rev1",
		Findings:   findings,
		CatalogDir: t.TempDir(),
	}
}

func catalogIndex(t *testing.T, catalogDir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(catalogDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != manifest.ManifestFile {
			return err
		}
		r, err := manifest.LoadResource(filepath.Dir(p))
		if err != nil {
			return nil
		}
		out[r.Manifest.ID] = filepath.Dir(p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestImportFindings(t *testing.T) {
	_, opts := importFixture(t)
	report, err := Import(opts)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if len(report.Written) == 0 {
		t.Fatalf("nothing written: %+v", report)
	}
	index := catalogIndex(t, opts.CatalogDir)
	for _, id := range []string{"foo", "reviewer", "deploy", "style", "build", "hooks", "server", "myres"} {
		if _, ok := index[id]; !ok {
			t.Errorf("resource %q not imported; have %v", id, sortedKeys(index))
		}
	}
	if _, err := os.Stat(filepath.Join(index["foo"], "asset.txt")); err != nil {
		t.Errorf("skill asset not preserved: %v", err)
	}
	src, err := os.ReadFile(filepath.Join(index["style"], "source.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"url: https://github.com/o/r", "revision: rev1"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("source.yaml missing %q:\n%s", want, src)
		}
	}
}

func TestImportIsIdempotent(t *testing.T) {
	_, opts := importFixture(t)
	if _, err := Import(opts); err != nil {
		t.Fatal(err)
	}
	report, err := Import(opts)
	if err != nil {
		t.Fatalf("second Import: %v", err)
	}
	if len(report.Written) != 0 {
		t.Fatalf("second import wrote %+v", report.Written)
	}
	if len(report.Skipped) == 0 {
		t.Fatal("second import should report skipped resources")
	}
}

func TestImportRenamesOnConflict(t *testing.T) {
	_, opts := importFixture(t)
	if _, err := Import(opts); err != nil {
		t.Fatal(err)
	}
	writeRepoFile(t, opts.Root, "rules/common/style.md", "# changed style\n")
	var changed Finding
	for _, f := range opts.Findings {
		if f.Path == "rules/common/style.md" {
			changed = f
		}
	}
	report, err := Import(ImportOptions{Root: opts.Root, Source: opts.Source, Revision: "rev2", Findings: []Finding{changed}, CatalogDir: opts.CatalogDir})
	if err != nil {
		t.Fatalf("Import: %v", err)
	}
	if report.Renamed["style"] != "style-r" {
		t.Fatalf("renamed = %v", report.Renamed)
	}
	if _, ok := catalogIndex(t, opts.CatalogDir)["style-r"]; !ok {
		t.Fatal("renamed resource not written")
	}
}

func TestImportDryRun(t *testing.T) {
	_, opts := importFixture(t)
	opts.DryRun = true
	report, err := Import(opts)
	if err != nil || len(report.Written) == 0 {
		t.Fatalf("dry run: %+v, %v", report, err)
	}
	entries, err := os.ReadDir(opts.CatalogDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("dry run wrote %v", entries)
	}
}

func TestImportErrors(t *testing.T) {
	root, opts := importFixture(t)
	opts.CatalogDir = ""
	if _, err := Import(opts); err == nil {
		t.Fatal("expected an error for a missing catalog directory")
	}
	opts.CatalogDir = t.TempDir()
	opts.Root = ""
	if _, err := Import(opts); err == nil {
		t.Fatal("expected an error for a missing root")
	}
	opts.Root = root
	opts.Findings = []Finding{{Path: "x", Kind: "unknown"}}
	if _, err := Import(opts); err == nil {
		t.Fatal("expected an error for an unknown kind")
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func TestImportRejectsInvalidID(t *testing.T) {
	root, opts := importFixture(t)
	writeRepoFile(t, root, "agents/bad-id.md", "---\nname: Bad Name\ndescription: bad\n---\n# bad\n")
	findings, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	opts.Findings = findings
	if _, err := Import(opts); err == nil || !strings.Contains(err.Error(), "id pattern") {
		t.Fatalf("err = %v", err)
	}
}

func TestImportKeepsTextThatNamesModels(t *testing.T) {
	root, opts := importFixture(t)
	body := "# foo\n\nUse Haiku for triage.\n\n```js\nawait createOrder({ id: 'o1' });\n```\n"
	writeRepoFile(t, root, "skills/foo/SKILL.md", "---\nname: foo\ndescription: Foo\n---\n"+body)
	writeRepoFile(t, root, "skills/foo/references/setup.md", body)
	if _, err := Import(opts); err != nil {
		t.Fatal(err)
	}
	dir := catalogIndex(t, opts.CatalogDir)["foo"]
	for _, name := range []string{"SKILL.md", "references/setup.md"} {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(got)) != strings.TrimSpace(body) {
			t.Errorf("%s was changed:\n%s", name, got)
		}
	}
}
