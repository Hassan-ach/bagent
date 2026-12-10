package bulk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/manifest"
	"github.com/Hassan-ach/bagent/internal/meta"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, filepath.Join(root, "skills", "golang-patterns", "SKILL.md"), `---
name: golang-patterns
description: Idiomatic Go patterns
tags: [go, patterns]
---

# Go Patterns
body
`)
	write(t, filepath.Join(root, "skills", "golang-patterns", "references", "notes.md"), "notes\n")
	write(t, filepath.Join(root, "skills", "react-testing", "SKILL.md"), `---
description: Testing React components
---
# React Testing
`)
	write(t, filepath.Join(root, "skills", "mystery", "SKILL.md"), "# Mystery\n")
	write(t, filepath.Join(root, "skills", "tdd-workflow", "SKILL.md"), "---\nname: tdd-workflow\ndescription: Test driven development\n---\n# TDD\n")
	write(t, filepath.Join(root, "agents", "go-reviewer.md"), "---\ndescription: Reviews Go code\n---\nYou review Go.\n")
	write(t, filepath.Join(root, "agents", "planner.md"), "---\ndescription: Plans work\n---\nYou plan.\n")
	write(t, filepath.Join(root, "commands", "plan.md"), "---\ndescription: Create a plan\n---\nPlan: $ARGUMENTS\n")
	write(t, filepath.Join(root, "commands", "tdd-workflow.md"), "---\ndescription: Run TDD\n---\nTDD command\n")
	write(t, filepath.Join(root, "prompts", "commit.md"), "---\ndescription: Commit helper\n---\nCommit\n")
	write(t, filepath.Join(root, "prompts", "agents", "build.txt"), "You build things.\n")
	write(t, filepath.Join(root, "instructions", "INSTRUCTIONS.md"), "---\ndescription: Global rules\n---\nRules\n")
	write(t, filepath.Join(root, "AGENTS.md"), "# Agents\n")
	write(t, filepath.Join(root, "WORKFLOW-GUIDE.md"), "# Workflow\n")
	write(t, filepath.Join(root, "hooks", "hooks.json"), `{"hooks":{}}`)
	write(t, filepath.Join(root, "hooks", "check.py"), "print('check')\n")
	write(t, filepath.Join(root, "plugins", "index.ts"), "export const plugin = {};\n")
	write(t, filepath.Join(root, "rules", "golang", "coding-style.md"), "---\ndescription: Go style\n---\n# Go style\n")
	write(t, filepath.Join(root, "rules", "common", "security.md"), "# Security\n")
	write(t, filepath.Join(root, "contexts", "dev.md"), "# Dev context\n")
	write(t, filepath.Join(root, "workflows", "review.workflow.js"), "export const meta = {};\n")
	write(t, filepath.Join(root, "mcp-configs", "mcp-servers.json"), `{"mcpServers":{}}`)
	write(t, filepath.Join(root, "skills", "broken", "README.txt"), "not markdown\n")
	return root
}

func TestRunImportsAndOrganizes(t *testing.T) {
	src := fixture(t)
	out := t.TempDir()
	report, err := Run(Options{Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out})
	if err != nil {
		t.Fatal(err)
	}
	// skills: 4, agents: 2 md + 1 txt prompt, commands: 2 (prompts/*.md skipped
	// because commands/ exists), rules: 2 + 2 rule groups + 1 context,
	// workflows: 1 + 1 workflow dir, automations: 2 + 1 mcp => 19
	if len(report.Written) != 19 {
		t.Fatalf("written = %d: %v", len(report.Written), report.Written)
	}
	expected := map[string]string{
		"golang-patterns": "languages/go",
		"react-testing":   "languages/typescript",
		"tdd-workflow":    "testing",
		"planner":         "planning",
		"go-reviewer":     "languages/go",
	}
	for id, category := range expected {
		m, err := findManifest(out, id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		if m.Category != category {
			t.Errorf("%s category = %q, want %q", id, m.Category, category)
		}
	}
	// tdd-workflow exists as both a skill and a command: the command is renamed.
	if report.Renamed["tdd-workflow (opencode)"] != "tdd-workflow-command" {
		t.Fatalf("renamed = %v", report.Renamed)
	}
	// primary body is frontmatter-free
	data, err := os.ReadFile(filepath.Join(out, "languages/go/skills/golang-patterns/SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "---") {
		t.Fatalf("frontmatter not stripped: %q", data)
	}
	if !strings.Contains(string(data), "# Go Patterns") {
		t.Fatalf("body missing: %q", data)
	}
	// supporting files are copied
	if _, err := os.Stat(filepath.Join(out, "languages/go/skills/golang-patterns/references/notes.md")); err != nil {
		t.Fatal(err)
	}
	// automation trees keep every file and live under automation/<id>
	hooks, err := findManifest(out, "hooks")
	if err != nil {
		t.Fatal(err)
	}
	if hooks.Type != domain.TypeAutomation || hooks.Category != "automation/hooks" {
		t.Fatalf("hooks = %+v", hooks)
	}
	if _, err := os.Stat(filepath.Join(out, "automation/hooks/automations/hooks/check.py")); err != nil {
		t.Fatal(err)
	}
	// ECC-style trees keep their names and get explicit categories
	for id, want := range map[string]string{
		"golang-coding-style": "rules/golang",
		"common-security":     "rules/common",
		"dev":                 "contexts",
		"review-workflow":     "workflows",
		"mcp-servers":         "mcp",
	} {
		m, err := findManifest(out, id)
		if err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		if m.Category != want {
			t.Errorf("%s category = %q, want %q", id, m.Category, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "workflows/workflows/review-workflow/review.workflow.js")); err != nil {
		t.Errorf("workflow file name not preserved: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "mcp/automations/mcp-servers/mcp-servers.json")); err != nil {
		t.Errorf("mcp file name not preserved: %v", err)
	}
	// non-markdown skill dir is skipped
	if _, err := findManifest(out, "broken"); err == nil {
		t.Fatal("broken skill should not be imported")
	}
	// every manifest loads through the canonical loader
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
	}
	count := 0
	err = filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == "manifest.yaml" {
			count++
			if _, err := manifest.LoadResource(filepath.Dir(path)); err != nil {
				t.Errorf("load %s: %v", path, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != 19 {
		t.Fatalf("manifest count = %d", count)
	}
}

func findManifest(root, id string) (domain.Manifest, error) {
	var found domain.Manifest
	ok := false
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "manifest.yaml" {
			return err
		}
		r, err := manifest.LoadResource(filepath.Dir(path))
		if err != nil {
			return err
		}
		if r.Manifest.ID == id {
			found = r.Manifest
			ok = true
		}
		return nil
	})
	if err == nil && !ok {
		return found, os.ErrNotExist
	}
	return found, err
}

func TestRunIsIdempotentAndProtectsUnmanagedFiles(t *testing.T) {
	src := fixture(t)
	out := t.TempDir()
	opts := Options{Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out}
	if _, err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(opts); err != nil {
		t.Fatalf("second run should succeed: %v", err)
	}
	// An unmanaged file at a target path is skipped, not overwritten.
	target := filepath.Join(out, "languages/go/agents/go-reviewer/go-reviewer.md")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("user content"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Remove it from the tracking file so it is unmanaged.
	tr, err := loadTracked(out)
	if err != nil {
		t.Fatal(err)
	}
	rec := tr.Resources["languages/go/agents/go-reviewer"]
	rec.Files = remove(rec.Files, "go-reviewer.md")
	tr.Resources["languages/go/agents/go-reviewer"] = rec
	if err := saveTracked(out, tr); err != nil {
		t.Fatal(err)
	}
	report, err := Run(opts)
	if err != nil {
		t.Fatal(err)
	}
	foundUnmanaged := false
	for _, skip := range report.Skipped {
		if strings.Contains(skip, "go-reviewer.md already exists and is not managed") {
			foundUnmanaged = true
		}
	}
	if !foundUnmanaged {
		t.Fatalf("skipped = %v", report.Skipped)
	}
	data, err := os.ReadFile(target)
	if err != nil || string(data) != "user content" {
		t.Fatalf("unmanaged file was modified: %q, %v", data, err)
	}
}

func remove(values []string, want string) []string {
	out := values[:0]
	for _, v := range values {
		if v != want {
			out = append(out, v)
		}
	}
	return out
}

func TestRunOnlyFilterAndDryRun(t *testing.T) {
	src := fixture(t)
	out := t.TempDir()
	report, err := Run(Options{
		Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out,
		Only: map[domain.ResourceType]bool{domain.TypeAgent: true}, DryRun: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.ByType["agent"] != 3 || len(report.ByType) != 1 {
		t.Fatalf("by type = %v", report.ByType)
	}
	if entries, err := os.ReadDir(out); err != nil || len(entries) != 0 {
		t.Fatalf("dry run wrote files: %v, %v", entries, err)
	}
}

func TestRunRenamesAcrossBatches(t *testing.T) {
	src := fixture(t)
	out := t.TempDir()
	if _, err := Run(Options{
		Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out,
		Only: map[domain.ResourceType]bool{domain.TypeSkill: true},
	}); err != nil {
		t.Fatal(err)
	}
	report, err := Run(Options{
		Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out,
		Only: map[domain.ResourceType]bool{domain.TypeCommand: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if report.Renamed["tdd-workflow (opencode)"] != "tdd-workflow-command" {
		t.Fatalf("renamed = %v", report.Renamed)
	}
	for _, id := range []string{"tdd-workflow", "tdd-workflow-command"} {
		if _, err := findManifest(out, id); err != nil {
			t.Fatalf("%s missing: %v", id, err)
		}
	}
}

func TestRunErrors(t *testing.T) {
	if _, err := Run(Options{OutputDir: t.TempDir()}); err == nil {
		t.Fatal("expected error without sources")
	}
	if _, err := Run(Options{Sources: []Source{{Name: "x", Root: t.TempDir()}}}); err == nil {
		t.Fatal("expected error without output dir")
	}
	if _, err := Run(Options{Sources: []Source{{Name: "x", Root: filepath.Join(t.TempDir(), "missing")}}, OutputDir: t.TempDir()}); err == nil {
		t.Fatal("expected error for missing source")
	}
}

func TestNormalizeAndClassify(t *testing.T) {
	ids := map[string]string{
		"Go Patterns":   "go-patterns",
		"  a__b--c  ":   "a-b-c",
		"Weird/Name.v2": "weird-name-v2",
		"UPPER":         "upper",
		"":              "",
	}
	for in, want := range ids {
		if got := meta.NormalizeID(in); got != want {
			t.Errorf("normalizeID(%q) = %q, want %q", in, got, want)
		}
	}
	cases := []struct {
		id, desc string
		tags     []string
		want     string
	}{
		{"golang-patterns", "Go code", nil, "languages/go"},
		{"react-reviewer", "", nil, "languages/typescript"},
		{"tdd-workflow", "", nil, "testing"},
		{"security-review", "", nil, "security"},
		{"postgres-patterns", "", nil, "databases"},
		{"docker-patterns", "", nil, "devops"},
		{"git-workflow", "", nil, "general/git"},
		{"random-name", "unrelated", nil, "engineering"},
		{"eval-harness", "", []string{"llm"}, "ai-llm"},
	}
	for _, tt := range cases {
		if got := classify(tt.id, tt.desc, tt.tags); got != tt.want {
			t.Errorf("classify(%q) = %q, want %q", tt.id, got, tt.want)
		}
	}
}

func TestRunReportCountsMatchWritten(t *testing.T) {
	src := fixture(t)
	out := t.TempDir()
	if _, err := Run(Options{Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out}); err != nil {
		t.Fatal(err)
	}
	// Re-running over an already-seeded catalog finds only duplicates: the
	// summary must not count entries that were not written.
	report, err := Run(Options{Sources: []Source{{Name: "opencode", Root: src}}, OutputDir: out, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Written) != 0 {
		t.Fatalf("written = %v", report.Written)
	}
	if len(report.ByType) != 0 || len(report.ByCategory) != 0 {
		t.Fatalf("summary counts skipped entries: byType=%v byCategory=%v", report.ByType, report.ByCategory)
	}
}

func TestRunImportsTopLevelRules(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "rules", "standalone.md"), "---\ndescription: Standalone rule\n---\n# Standalone\n")
	out := t.TempDir()
	report, err := Run(Options{Sources: []Source{{Name: "demo", Root: root}}, OutputDir: out, Paths: []string{"rules"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Written) != 1 {
		t.Fatalf("written = %v", report.Written)
	}
	m, err := findManifest(out, "standalone")
	if err != nil {
		t.Fatal(err)
	}
	if m.Category != "rules" || m.Type != domain.TypeRule {
		t.Fatalf("manifest = %+v", m)
	}
}
