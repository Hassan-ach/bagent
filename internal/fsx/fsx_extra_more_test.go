package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestWriteFileFailsWhenParentIsAFile(t *testing.T) {
	root := t.TempDir()
	if err := WriteFile(root, "blocker", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := WriteFile(root, "blocker/child.txt", []byte("y"), 0o644)
	if err == nil || !strings.Contains(err.Error(), "create parent") {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteFileFailsWhenTargetIsDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(root, "dir", []byte("x"), 0o644); err == nil {
		t.Fatal("expected rename error when target is a directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}
}

func TestWriteFileFailsWhenDirectoryIsReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if err := WriteFile(root, "locked/f.txt", []byte("x"), 0o644); err == nil {
		t.Fatal("expected temp file creation error in read-only directory")
	}
}

func TestRemoveErrors(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dir", "child"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Remove(root, "dir"); err == nil || !strings.Contains(err.Error(), "remove dir") {
		t.Fatalf("err = %v", err)
	}
	if err := Remove(root, "../escape"); !errors.Is(err, domain.ErrPathTraversal) {
		t.Fatalf("traversal err = %v", err)
	}
	if err := Remove(root, ""); err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestWriteFileEmptyPath(t *testing.T) {
	if err := WriteFile(t.TempDir(), "", []byte("x"), 0o644); err == nil {
		t.Fatal("expected error for empty path")
	}
}
