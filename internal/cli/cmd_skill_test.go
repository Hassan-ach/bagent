package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func writeSkillResource(t *testing.T, root, id string, files map[string]string) {
	t.Helper()
	dir := filepath.Join(root, "catalog", "general", "skills", id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(files[name]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var b strings.Builder
	b.WriteString("id: " + id + "\nname: " + id + "\nversion: 0.1.0\ntype: skill\ncategory: general\n")
	b.WriteString("description: test " + id + "\ntags: [agents]\ncompatibility:\n  harnesses: []\nfiles:\n")
	for _, name := range names {
		b.WriteString("  - " + name + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSkillInstallCopiesFilesAndDefaultsToBagentCLI(t *testing.T) {
	project := t.TempDir()
	writeSkillResource(t, project, "bagent-cli", map[string]string{
		"SKILL.md":               "# bagent-cli\n",
		"references/commands.md": "commands\n",
	})
	dest := t.TempDir()

	out, err := runCLI(t, project, "skill", "install", "--dest", dest)
	if err != nil {
		t.Fatalf("skill install: %q, %v", out, err)
	}
	if !strings.Contains(out, "Installed bagent-cli") {
		t.Fatalf("unexpected output: %q", out)
	}
	for _, rel := range []string{"bagent-cli/SKILL.md", "bagent-cli/references/commands.md"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing %s: %v", rel, err)
		}
	}

	out, err = runCLI(t, project, "skill", "install", "bagent-cli", "--dest", dest)
	if err != nil || !strings.Contains(out, "Already up to date") {
		t.Fatalf("second install: %q, %v", out, err)
	}
}

func TestSkillInstallDefaultDest(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	project := t.TempDir()
	writeSkillResource(t, project, "bagent-cli", map[string]string{"SKILL.md": "# bagent-cli\n"})

	out, err := runCLI(t, project, "skill", "install")
	if err != nil {
		t.Fatalf("skill install: %q, %v", out, err)
	}
	want := filepath.Join(home, ".agents", "skills", "bagent-cli", "SKILL.md")
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("missing default destination %s: %v", want, err)
	}
}

func TestSkillInstallDefaultDestWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	project := t.TempDir()
	writeSkillResource(t, project, "bagent-cli", map[string]string{"SKILL.md": "# bagent-cli\n"})

	out, err := runCLI(t, project, "skill", "install")
	if err == nil || !strings.Contains(err.Error(), "home directory") {
		t.Fatalf("expected home-directory error, got %q, %v", out, err)
	}
}

func TestSkillInstallRejectsSkillWithoutFiles(t *testing.T) {
	project := t.TempDir()
	writeSkillResource(t, project, "empty-skill", map[string]string{})

	out, err := runCLI(t, project, "skill", "install", "empty-skill", "--dest", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "declares no files") {
		t.Fatalf("expected no-files error, got %q, %v", out, err)
	}
}

func TestSkillInstallRejectsNonSkill(t *testing.T) {
	project := t.TempDir()
	writeCatResource(t, project, "alpha", domain.TypeAgent)
	out, err := runCLI(t, project, "skill", "install", "alpha", "--dest", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "not a skill") {
		t.Fatalf("expected non-skill error, got %q, %v", out, err)
	}
}

func TestSkillInstallConflictNeedsForce(t *testing.T) {
	project := t.TempDir()
	writeSkillResource(t, project, "bagent-cli", map[string]string{"SKILL.md": "# original\n"})
	dest := t.TempDir()
	if _, err := runCLI(t, project, "skill", "install", "--dest", dest); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dest, "bagent-cli", "SKILL.md")
	if err := os.WriteFile(path, []byte("# edited by the user\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCLI(t, project, "skill", "install", "--dest", dest)
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("expected conflict error, got %q, %v", out, err)
	}
	if data, _ := os.ReadFile(path); string(data) != "# edited by the user\n" {
		t.Fatalf("conflict changed the file: %q", data)
	}

	out, err = runCLI(t, project, "skill", "install", "--dest", dest, "--force")
	if err != nil {
		t.Fatalf("forced install: %q, %v", out, err)
	}
	if data, _ := os.ReadFile(path); string(data) != "# original\n" {
		t.Fatalf("forced install did not overwrite: %q", data)
	}
}

func TestSkillInstallMultipleIDsAndJSON(t *testing.T) {
	project := t.TempDir()
	writeSkillResource(t, project, "bagent-cli", map[string]string{"SKILL.md": "# bagent-cli\n"})
	writeSkillResource(t, project, "stacked-delivery", map[string]string{
		"SKILL.md":               "# stacked-delivery\n",
		"references/delivery.md": "rules\n",
	})
	dest := t.TempDir()

	out, err := runCLI(t, project, "skill", "install", "bagent-cli", "stacked-delivery", "--dest", dest, "--json")
	if err != nil {
		t.Fatalf("skill install --json: %q, %v", out, err)
	}
	if !strings.Contains(out, `"id": "stacked-delivery"`) || !strings.Contains(out, `"changed": true`) {
		t.Fatalf("unexpected json: %q", out)
	}
	if _, err := os.Stat(filepath.Join(dest, "stacked-delivery", "references", "delivery.md")); err != nil {
		t.Fatal(err)
	}
}
