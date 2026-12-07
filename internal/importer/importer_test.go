package importer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

const skillFixture = `---
name: golang-patterns
description: Idiomatic Go patterns
metadata:
  origin: community
  author: someone
---

# Go Patterns

Body text.
`

const agentFixture = `---
description: Reviews Go code
mode: subagent
tools: read, grep
---

You are a Go reviewer.
`

func TestFromSKILLMD(t *testing.T) {
	path := filepath.Join(t.TempDir(), "SKILL.md")
	if err := os.WriteFile(path, []byte(skillFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := FromSKILLMD(path, "languages/go")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "golang-patterns" || r.Manifest.Name != "Go Patterns" {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
	if r.Manifest.Version != "0.1.0" || r.Manifest.Type != domain.TypeSkill {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
	if r.Manifest.Category != "languages/go" {
		t.Fatalf("category = %q", r.Manifest.Category)
	}
	if r.Content.Body != "# Go Patterns\n\nBody text.\n" {
		t.Fatalf("body = %q", r.Content.Body)
	}
	if len(r.Content.Files) != 1 || string(r.Content.Files["SKILL.md"]) != r.Content.Body {
		t.Fatalf("files = %v", r.Content.Files)
	}
}

func TestFromAgentMD(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reviewer.md")
	if err := os.WriteFile(path, []byte(agentFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := FromAgentMD(path, "code-review/general")
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.Type != domain.TypeAgent || r.Manifest.Description != "Reviews Go code" {
		t.Fatalf("manifest = %+v", r.Manifest)
	}
	if r.Manifest.ID != "reviewer" {
		t.Fatalf("id = %q", r.Manifest.ID)
	}
	if r.Content.Body != "You are a Go reviewer.\n" {
		t.Fatalf("body = %q", r.Content.Body)
	}
}

func TestImportRejectsMissingAndMalformed(t *testing.T) {
	if _, err := FromSKILLMD(filepath.Join(t.TempDir(), "missing.md"), "general"); err == nil {
		t.Fatal("expected error for missing file")
	}
	path := filepath.Join(t.TempDir(), "SKILL.md")
	if err := os.WriteFile(path, []byte("---\nname: [broken\n---\nbody"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := FromSKILLMD(path, "general"); err == nil {
		t.Fatal("expected error for malformed frontmatter")
	}
}

func TestExportProject(t *testing.T) {
	root := t.TempDir()
	agents := filepath.Join(root, ".agents")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"config.yaml", "manifest.json", "bagent.lock.json"} {
		if err := os.WriteFile(filepath.Join(agents, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dest := t.TempDir()
	files, err := ExportProject(root, dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("exported = %v", files)
	}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(dest, name))
		if err != nil || string(data) != name {
			t.Fatalf("export %s = %q, %v", name, data, err)
		}
	}
}
