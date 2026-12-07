package fetch

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func skipWithoutGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newGitRepo(t *testing.T) string {
	t.Helper()
	skipWithoutGit(t)
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# skill\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func TestClone(t *testing.T) {
	repo := newGitRepo(t)
	head := runGit(t, repo, "rev-parse", "HEAD")
	cache := t.TempDir()

	res, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache})
	if err != nil {
		t.Fatalf("Clone: %v", err)
	}
	if res.Cached {
		t.Fatal("first clone should not reuse the cache")
	}
	if res.Revision != head {
		t.Fatalf("revision = %q, want %q", res.Revision, head)
	}
	if _, err := os.Stat(filepath.Join(res.Dir, "SKILL.md")); err != nil {
		t.Fatalf("cloned file missing: %v", err)
	}

	// A second run for the same link and ref reuses the clone.
	again, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache})
	if err != nil {
		t.Fatalf("Clone again: %v", err)
	}
	if !again.Cached || again.Dir != res.Dir || again.Revision != head {
		t.Fatalf("second clone = %+v, want cached %s", again, res.Dir)
	}

	// --refresh replaces the cached clone.
	refreshed, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache, Refresh: true})
	if err != nil {
		t.Fatalf("Clone refresh: %v", err)
	}
	if refreshed.Cached || refreshed.Dir != res.Dir {
		t.Fatalf("refreshed clone = %+v", refreshed)
	}

	// A different ref gets its own cache entry.
	runGit(t, repo, "branch", "feature")
	feature, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache, Ref: "feature"})
	if err != nil {
		t.Fatalf("Clone ref: %v", err)
	}
	if feature.Cached || feature.Dir == res.Dir || feature.Revision != head {
		t.Fatalf("feature clone = %+v", feature)
	}

	// A corrupted cache entry is rebuilt.
	if err := os.RemoveAll(filepath.Join(res.Dir, ".git")); err != nil {
		t.Fatal(err)
	}
	rebuilt, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache})
	if err != nil {
		t.Fatalf("Clone rebuild: %v", err)
	}
	if rebuilt.Cached {
		t.Fatal("corrupted cache should be rebuilt, not reused")
	}
}

func TestCloneErrors(t *testing.T) {
	repo := newGitRepo(t)
	cache := t.TempDir()
	if _, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache, GitBinary: "/nonexistent/git"}); err == nil || !strings.Contains(err.Error(), "git is required") {
		t.Fatalf("missing git error = %v", err)
	}
	if _, err := Clone(context.Background(), "file://"+repo, CloneOptions{CacheDir: cache, Ref: "does-not-exist"}); err == nil {
		t.Fatal("expected an error for an unknown ref")
	}
	if _, err := Clone(context.Background(), "https://example.com/plain/file.md", CloneOptions{CacheDir: cache}); err == nil {
		t.Fatal("expected an error for an unsupported link")
	}
}

func TestRedactText(t *testing.T) {
	got := redactText("fatal: could not read https://user:tok@example.com/repo.git")
	if strings.Contains(got, "tok") || !strings.Contains(got, "https://***@example.com") {
		t.Fatalf("redacted = %q", got)
	}
	if got := redactText("plain error"); got != "plain error" {
		t.Fatalf("plain = %q", got)
	}
}
