package discovery

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSkipDir(t *testing.T) {
	for _, name := range []string{".git", "node_modules", "vendor", "dist", "build", "target", ".venv", "venv", "__pycache__", ".next", "coverage", "sessions"} {
		if !SkipDir(name) {
			t.Errorf("SkipDir(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"skills", "agents", "hooks", "plugins", "src"} {
		if SkipDir(name) {
			t.Errorf("SkipDir(%q) = true, want false", name)
		}
	}
}

func TestConfigRest(t *testing.T) {
	tests := map[string][]string{
		".claude/agents/extra.md": {"agents", "extra.md"},
		".opencode/skills/foo":    {"skills", "foo"},
		"agents/extra.md":         {"agents", "extra.md"},
		".git/config":             {".git", "config"},
	}
	for rel, want := range tests {
		if got := ConfigRest(rel); !reflect.DeepEqual(got, want) {
			t.Errorf("ConfigRest(%q) = %v, want %v", rel, got, want)
		}
	}
}

func TestIsManifestDir(t *testing.T) {
	dir := t.TempDir()
	if IsManifestDir(dir) {
		t.Fatal("empty dir reported as manifest dir")
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte("id: x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !IsManifestDir(dir) {
		t.Fatal("manifest dir not detected")
	}
	parent := t.TempDir()
	if err := os.Mkdir(filepath.Join(parent, "manifest.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if IsManifestDir(parent) {
		t.Fatal("a directory named manifest.yaml should not count")
	}
}

func TestBundleKind(t *testing.T) {
	tests := []struct {
		segs []string
		kind string
		ok   bool
	}{
		{[]string{"hooks"}, "hook", true},
		{[]string{"plugins"}, "plugin", true},
		{[]string{"hooks", "nested"}, "", false},
		{[]string{"agents"}, "", false},
		{nil, "", false},
	}
	for _, tc := range tests {
		kind, ok := BundleKind(tc.segs)
		if kind != tc.kind || ok != tc.ok {
			t.Errorf("BundleKind(%v) = %q, %v; want %q, %v", tc.segs, kind, ok, tc.kind, tc.ok)
		}
	}
}
