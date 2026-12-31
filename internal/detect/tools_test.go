package detect

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFindTool(t *testing.T) {
	bin, home := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	name := "codex"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	for _, path := range []string{filepath.Join(bin, name), filepath.Join(home, ".opencode", "bin", "opencode")} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	for harness, want := range map[string]bool{
		"codex": true, "opencode": true, "claude": false, "gemini": false, "third-party": true,
	} {
		if got := FindTool(harness); got.Installed != want {
			t.Errorf("FindTool(%q).Installed = %v, want %v", harness, got.Installed, want)
		}
	}
	for harness := range tools {
		if FindTool(harness).Setup == "" {
			t.Errorf("%s has no setup hint", harness)
		}
	}
}
