package fsx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSafePath(t *testing.T) {
	root := t.TempDir()
	tests := []struct {
		rel     string
		wantErr bool
	}{
		{"skills/x/SKILL.md", false},
		{".agents/config.yaml", false},
		{"../escape", true},
		{"/etc/passwd", true},
		{"a/../../b", true},
		{"", true},
		{".", false},
	}
	for _, tt := range tests {
		got, err := SafePath(root, tt.rel)
		if (err != nil) != tt.wantErr {
			t.Errorf("SafePath(%q) error = %v, wantErr %v", tt.rel, err, tt.wantErr)
			continue
		}
		if err == nil && got == "" {
			t.Errorf("SafePath(%q) returned empty path", tt.rel)
		}
	}
}

func TestWriteFileIsAtomicAndCreatesParents(t *testing.T) {
	root := t.TempDir()
	rel := "a/b/c.txt"
	if err := WriteFile(root, rel, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "first" {
		t.Fatalf("got %q", data)
	}
	if err := WriteFile(root, rel, []byte("second"), 0o644); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "second" {
		t.Fatalf("got %q", data)
	}
	entries, err := os.ReadDir(filepath.Join(root, "a", "b"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if len(e.Name()) > 5 && e.Name()[:5] == ".tmp-" {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}
}

func TestWriteFileRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if err := WriteFile(root, "../outside", []byte("x"), 0o644); err == nil {
		t.Fatal("expected traversal error")
	}
}
