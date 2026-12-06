package hash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBytesIsStableAndDifferent(t *testing.T) {
	a := Bytes([]byte("hello"))
	b := Bytes([]byte("hello"))
	c := Bytes([]byte("world"))
	if a != b {
		t.Fatal("hashing the same bytes should be stable")
	}
	if a == c {
		t.Fatal("different bytes should have different hashes")
	}
	if len(a) != 64 {
		t.Fatalf("SHA-256 hex should be 64 chars, got %d", len(a))
	}
}

func TestFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := File(p)
	if err != nil {
		t.Fatal(err)
	}
	if got != Bytes([]byte("abc")) {
		t.Fatalf("File hash = %s, want %s", got, Bytes([]byte("abc")))
	}
	if _, err := File(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestDirIsDeterministicAndOrderIndependent(t *testing.T) {
	a := t.TempDir()
	b := t.TempDir()
	files := map[string]string{
		"manifest.yaml": "id: x\n",
		"SKILL.md":      "# body\n",
		"refs/note.txt": "note\n",
	}
	for dir := range map[string]string{a: "", b: ""} {
		for rel, data := range files {
			p := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	ha, err := Dir(a)
	if err != nil {
		t.Fatal(err)
	}
	hb, err := Dir(b)
	if err != nil {
		t.Fatal(err)
	}
	if ha != hb {
		t.Fatalf("Dir hashes differ: %s vs %s", ha, hb)
	}
	if err := os.WriteFile(filepath.Join(a, "SKILL.md"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hc, err := Dir(a)
	if err != nil {
		t.Fatal(err)
	}
	if hc == ha {
		t.Fatal("changing a file must change the directory hash")
	}
}
