package importer

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/meta"
)

func writeFixtureMore(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFromSKILLMDNoFrontmatterMore(t *testing.T) {
	path := writeFixtureMore(t, "plain.md", "# Plain\n\nNo frontmatter here.\n")
	r, err := FromSKILLMD(path, "general")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "plain" {
		t.Fatalf("id = %q, want plain", r.Manifest.ID)
	}
	if r.Manifest.Description != "Imported skill plain" {
		t.Fatalf("description = %q", r.Manifest.Description)
	}
	if !reflect.DeepEqual(r.Manifest.Tags, []string{"skill"}) {
		t.Fatalf("tags = %v", r.Manifest.Tags)
	}
	if r.Content.Body != "# Plain\n\nNo frontmatter here.\n" {
		t.Fatalf("body = %q", r.Content.Body)
	}
}

func TestFromSKILLMDTagsMore(t *testing.T) {
	path := writeFixtureMore(t, "SKILL.md", "---\nname: tagged\ndescription: Has tags\ntags:\n  - alpha\n  - beta\n---\nbody\n")
	r, err := FromSKILLMD(path, "general")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"skill", "alpha", "beta"}; !reflect.DeepEqual(r.Manifest.Tags, want) {
		t.Fatalf("tags = %v, want %v", r.Manifest.Tags, want)
	}
	if r.Manifest.Description != "Has tags" {
		t.Fatalf("description = %q", r.Manifest.Description)
	}
}

func TestFromSKILLMDNonStringFieldsMore(t *testing.T) {
	path := writeFixtureMore(t, "fallback.md", "---\nname:\n  - not-a-string\ntags: not-a-list\n---\nbody\n")
	r, err := FromSKILLMD(path, "general")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "fallback" {
		t.Fatalf("id = %q, want fallback", r.Manifest.ID)
	}
	if !reflect.DeepEqual(r.Manifest.Tags, []string{"skill"}) {
		t.Fatalf("tags = %v", r.Manifest.Tags)
	}
}

func TestFromSKILLMDMixedTagListMore(t *testing.T) {
	path := writeFixtureMore(t, "SKILL.md", "---\nname: mixed\ntags:\n  - 42\n  - keep\n---\nbody\n")
	r, err := FromSKILLMD(path, "general")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"skill", "keep"}; !reflect.DeepEqual(r.Manifest.Tags, want) {
		t.Fatalf("tags = %v, want %v", r.Manifest.Tags, want)
	}
}

func TestFromAgentMDToolsMore(t *testing.T) {
	path := writeFixtureMore(t, "helper.md", "---\nname: helper\ndescription: Helps out\ntools:\n  - read\n  - grep\n---\nDo the thing.\n")
	r, err := FromAgentMD(path, "general/helper")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.Type != domain.TypeAgent {
		t.Fatalf("type = %q", r.Manifest.Type)
	}
	if want := []string{"read", "grep"}; !reflect.DeepEqual(r.Manifest.Requirements.Tools, want) {
		t.Fatalf("tools = %v, want %v", r.Manifest.Requirements.Tools, want)
	}
	if _, ok := r.Content.Files["helper.md"]; !ok {
		t.Fatalf("files = %v", r.Content.Files)
	}
	if !reflect.DeepEqual(r.Manifest.Files, []string{"helper.md"}) {
		t.Fatalf("manifest files = %v", r.Manifest.Files)
	}
}

func TestFromAgentMDNoFrontmatterMore(t *testing.T) {
	path := writeFixtureMore(t, "reviewer.md", "You review code.\n")
	r, err := FromAgentMD(path, "code-review")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "reviewer" || r.Manifest.Description != "Imported agent reviewer" {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
}

func TestFromCommandMDMore(t *testing.T) {
	path := writeFixtureMore(t, "deploy.md", "---\nname: deploy\ndescription: Deploy the app\n---\nRun the deployment.\n")
	r, err := FromCommandMD(path, "ops")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.Type != domain.TypeCommand || r.Manifest.ID != "deploy" {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
	if r.Manifest.Description != "Deploy the app" {
		t.Fatalf("description = %q", r.Manifest.Description)
	}
	if !reflect.DeepEqual(r.Manifest.Files, []string{"deploy.md"}) {
		t.Fatalf("files = %v", r.Manifest.Files)
	}
	if r.Content.Body != "Run the deployment.\n" {
		t.Fatalf("body = %q", r.Content.Body)
	}
}

func TestFromCommandMDNoFrontmatterMore(t *testing.T) {
	path := writeFixtureMore(t, "deploy.md", "Just do it.\n")
	r, err := FromCommandMD(path, "ops")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "deploy" || r.Manifest.Description != "Imported command deploy" {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
}

func TestImporterReadErrorsMore(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.md")
	if _, err := FromSKILLMD(missing, "general"); err == nil {
		t.Fatal("FromSKILLMD: expected read error")
	}
	if _, err := FromAgentMD(missing, "general"); err == nil {
		t.Fatal("FromAgentMD: expected read error")
	}
	if _, err := FromCommandMD(missing, "general"); err == nil {
		t.Fatal("FromCommandMD: expected read error")
	}
}

func TestSplitFrontmatterErrorsMore(t *testing.T) {
	if _, _, err := meta.Split([]byte("---\nname: unterminated\n")); err == nil || !strings.Contains(err.Error(), "unterminated") {
		t.Fatalf("err = %v, want unterminated frontmatter", err)
	}
	if _, _, err := meta.Split([]byte("---\nname: [broken\n---\nbody")); err == nil || !strings.Contains(err.Error(), "parse frontmatter") {
		t.Fatalf("err = %v, want parse error", err)
	}
}

func TestSplitFrontmatterEmptyBlockMore(t *testing.T) {
	fields, body, err := meta.Split([]byte("---\n\n---\nbody text\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 0 {
		t.Fatalf("meta = %v, want empty map", fields)
	}
	if body != "body text\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestHumanizeEdgeCasesMore(t *testing.T) {
	tests := map[string]string{
		"golang-patterns":  "Go Patterns",
		"a--b__c":          "A B C",
		"golang":           "Go",
		"":                 "",
		"single":           "Single",
		"snake_case_name":  "Snake Case Name",
		"golang_golang_go": "Go Go Go",
	}
	for in, want := range tests {
		if got := meta.Humanize(in); got != want {
			t.Errorf("humanize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestExportProjectPartialMore(t *testing.T) {
	root := t.TempDir()
	agents := filepath.Join(root, ".agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "config.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "export")
	files, err := ExportProject(root, dest)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(files, []string{"config.yaml"}) {
		t.Fatalf("exported = %v, want [config.yaml]", files)
	}
	if _, err := os.Stat(filepath.Join(dest, "manifest.json")); !os.IsNotExist(err) {
		t.Fatalf("manifest.json should not be exported: %v", err)
	}
}

func TestExportProjectMkdirErrorMore(t *testing.T) {
	root := t.TempDir()
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportProject(root, filepath.Join(blocker, "sub")); err == nil {
		t.Fatal("expected mkdir error when dest is below a file")
	}
}
