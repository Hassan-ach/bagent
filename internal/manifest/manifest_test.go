package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestLoadResource(t *testing.T) {
	dir := t.TempDir()
	yaml := `id: golang-patterns
name: Go Patterns
version: 0.1.0
type: skill
category: languages/go
description: Idiomatic Go patterns
tags: [go, patterns]
files:
  - SKILL.md
compatibility:
  harnesses:
    - name: opencode
      strategy: native
      features: [frontmatter]
requirements:
  languages: [go]
`
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# Go Patterns\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := LoadResource(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Manifest.ID != "golang-patterns" || r.Manifest.Version != "0.1.0" {
		t.Fatalf("unexpected manifest: %+v", r.Manifest)
	}
	if r.Manifest.Type != domain.TypeSkill {
		t.Fatalf("type = %q", r.Manifest.Type)
	}
	if r.Content.Body != "# Go Patterns\n" {
		t.Fatalf("body = %q", r.Content.Body)
	}
	if len(r.Content.Files) != 1 {
		t.Fatalf("files = %v", r.Content.Files)
	}
}

func TestLoadResourceErrors(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadResource(dir); err == nil {
		t.Fatal("expected error when manifest.yaml is missing")
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("id: x\nfiles: [missing.md]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadResource(dir); err == nil {
		t.Fatal("expected error when a declared file is missing")
	}
}

func TestProjectAndLockfileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cfg := domain.ProjectConfig{
		Version:   1,
		Project:   "demo",
		Resources: []domain.SelectedResource{{ID: "golang-patterns", Direct: true}},
		Harnesses: []string{"opencode"},
		Conflict:  domain.ConflictFail,
	}
	cfgPath := filepath.Join(dir, "config.yaml")
	if err := SaveProject(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := LoadProject(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if got.Project != "demo" || len(got.Resources) != 1 || got.Harnesses[0] != "opencode" {
		t.Fatalf("config round trip failed: %+v", got)
	}
	lock := domain.Lockfile{Version: 1, Resources: map[string]domain.LockedResource{
		"golang-patterns": {ID: "golang-patterns", Version: "0.1.0", Checksum: "abc", Files: []domain.LockedFile{{Path: "SKILL.md", SHA256: "def"}}},
	}}
	lockPath := filepath.Join(dir, "bagent.lock.json")
	if err := SaveLockfile(lockPath, lock); err != nil {
		t.Fatal(err)
	}
	gotLock, err := LoadLockfile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	if gotLock.Resources["golang-patterns"].Checksum != "abc" {
		t.Fatalf("lock round trip failed: %+v", gotLock)
	}
}

func TestInstalledRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "manifest.json")
	want := []domain.InstalledEntry{{ID: "x", Version: "0.1.0", Checksum: "c", Direct: true, Files: []string{"SKILL.md"}}}
	if err := SaveInstalled(p, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadInstalled(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "x" || !got[0].Direct {
		t.Fatalf("round trip failed: %+v", got)
	}
}
