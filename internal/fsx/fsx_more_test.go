package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestRemoveExistingAndMissingFile(t *testing.T) {
	root := t.TempDir()
	rel := "a/file.txt"
	path := filepath.Join(root, filepath.FromSlash(rel))

	if err := WriteFile(root, rel, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Exists(path) {
		t.Fatal("Exists should report a written file")
	}
	if !Exists(root) {
		t.Fatal("Exists should report an existing directory")
	}
	if Exists(filepath.Join(root, "never-created")) {
		t.Fatal("Exists reported a missing path as present")
	}

	if err := Remove(root, rel); err != nil {
		t.Fatalf("Remove(existing): %v", err)
	}
	if Exists(path) {
		t.Fatal("Remove should delete the file")
	}

	// Removing an already-missing file is a no-op.
	if err := Remove(root, rel); err != nil {
		t.Fatalf("Remove(missing) should be a no-op: %v", err)
	}
}

func TestSafePathRelativeRootAndNestedPaths(t *testing.T) {
	root := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relRoot, err := filepath.Rel(cwd, root)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.IsAbs(relRoot) || relRoot == "." {
		t.Fatalf("test setup: root %q is not a relative directory", relRoot)
	}

	tests := []struct {
		name    string
		root    string
		rel     string
		want    string
		wantErr bool
	}{
		{name: "relative root", root: relRoot, rel: "a/b/c.txt", want: filepath.Join(root, "a", "b", "c.txt")},
		{name: "nested with dot segments", root: root, rel: "a/./b/../c.txt", want: filepath.Join(root, "a", "c.txt")},
		{name: "dot is root", root: root, rel: ".", want: root},
		{name: "relative traversal", root: relRoot, rel: "../escape", wantErr: true},
		{name: "parent traversal", root: root, rel: "..", wantErr: true},
		{name: "embedded traversal", root: root, rel: "a/../../b", wantErr: true},
		{name: "absolute path", root: root, rel: "/etc/passwd", wantErr: true},
		{name: "empty", root: root, rel: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SafePath(tt.root, tt.rel)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("SafePath(%q, %q) = %q, want error", tt.root, tt.rel, got)
				}
				if tt.rel != "" && !errors.Is(err, domain.ErrPathTraversal) {
					t.Fatalf("error = %v, want ErrPathTraversal", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("SafePath(%q, %q): %v", tt.root, tt.rel, err)
			}
			if got != tt.want {
				t.Fatalf("SafePath(%q, %q) = %q, want %q", tt.root, tt.rel, got, tt.want)
			}
		})
	}
}

func TestWriteFileInvalidModeEmptyDataAndTraversal(t *testing.T) {
	root := t.TempDir()

	// A zero (or otherwise unusual) permission mode is accepted: Chmod simply
	// applies the permission bits, so writing must not fail.
	if err := WriteFile(root, "zero.txt", []byte("z"), 0); err != nil {
		t.Fatalf("WriteFile with mode 0: %v", err)
	}
	if !Exists(filepath.Join(root, "zero.txt")) {
		t.Fatal("file with mode 0 was not created")
	}

	// Deeply nested parents are created automatically.
	rel := "a/b/c/d/e/f/deep.txt"
	if err := WriteFile(root, rel, []byte("deep"), 0o600); err != nil {
		t.Fatalf("WriteFile nested: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil || string(data) != "deep" {
		t.Fatalf("nested content = %q, %v", data, err)
	}
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 600", got)
	}

	// Overwriting replaces the whole file atomically, leaving no temp files.
	if err := WriteFile(root, rel, []byte("new"), 0o644); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	data, err = os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil || string(data) != "new" {
		t.Fatalf("overwritten content = %q, %v", data, err)
	}
	entries, err := os.ReadDir(filepath.Join(root, "a", "b", "c", "d", "e", "f"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp-") {
			t.Fatalf("temporary file left behind: %s", e.Name())
		}
	}

	// Empty data is written as an empty file.
	if err := WriteFile(root, "empty.txt", nil, 0o644); err != nil {
		t.Fatalf("empty write: %v", err)
	}
	info, err = os.Stat(filepath.Join(root, "empty.txt"))
	if err != nil || info.Size() != 0 {
		t.Fatalf("empty file: info = %v, err = %v", info, err)
	}

	for _, bad := range []string{"../outside", "a/../../outside", "/etc/passwd"} {
		if err := WriteFile(root, bad, []byte("x"), 0o644); !errors.Is(err, domain.ErrPathTraversal) {
			t.Fatalf("WriteFile(%q) error = %v, want ErrPathTraversal", bad, err)
		}
	}
}
