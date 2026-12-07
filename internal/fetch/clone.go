package fetch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Hassan-ach/bagent/internal/meta"
)

// CloneOptions controls a repository clone.
type CloneOptions struct {
	Ref       string // overrides the ref from the link
	GitBinary string // empty means "git" from PATH
	CacheDir  string // empty means <tmp>/bagent/repos
	Refresh   bool   // discard any cached clone and fetch again
}

// CloneResult is a shallow clone in the local repository cache.
type CloneResult struct {
	Source   Source
	Dir      string
	Revision string
	Cached   bool // true when an existing clone was reused
}

// Clone shallow-clones the repository behind rawURL into the clone cache.
// Repeated calls for the same link and ref reuse the cached clone.
func Clone(ctx context.Context, rawURL string, opts CloneOptions) (CloneResult, error) {
	src, err := ParseURL(rawURL)
	if err != nil {
		return CloneResult{}, err
	}
	if ref := strings.TrimSpace(opts.Ref); ref != "" {
		src.Ref = ref
	}
	root := cloneCacheDir(opts)
	if err := os.MkdirAll(root, 0o755); err != nil {
		return CloneResult{}, fmt.Errorf("create clone cache: %w", err)
	}
	dir := filepath.Join(root, cacheKey(src))
	if !opts.Refresh && isGitRepo(dir) {
		if rev, err := gitRevision(ctx, dir, opts.GitBinary); err == nil {
			return CloneResult{Source: src, Dir: dir, Revision: rev, Cached: true}, nil
		}
	}
	tmp, err := os.MkdirTemp(root, ".clone-*")
	if err != nil {
		return CloneResult{}, fmt.Errorf("create temp dir: %w", err)
	}
	rev, err := cloneGit(ctx, src, tmp, opts.GitBinary)
	if err != nil {
		_ = os.RemoveAll(tmp)
		return CloneResult{}, err
	}
	if err := os.RemoveAll(dir); err != nil {
		_ = os.RemoveAll(tmp)
		return CloneResult{}, fmt.Errorf("replace clone cache: %w", err)
	}
	if err := os.Rename(tmp, dir); err != nil {
		// Another process may have populated the cache first; reuse it.
		_ = os.RemoveAll(tmp)
		rev, revErr := gitRevision(ctx, dir, opts.GitBinary)
		if revErr != nil {
			return CloneResult{}, fmt.Errorf("store clone cache: %w", err)
		}
		return CloneResult{Source: src, Dir: dir, Revision: rev, Cached: true}, nil
	}
	return CloneResult{Source: src, Dir: dir, Revision: rev}, nil
}

// cloneCacheDir resolves the repository cache root. It lives under the system
// temp directory so clones survive between runs but are cleared on reboot.
func cloneCacheDir(opts CloneOptions) string {
	if opts.CacheDir != "" {
		return opts.CacheDir
	}
	return filepath.Join(os.TempDir(), "bagent", "repos")
}

// cacheKey is a readable name plus a short hash of the clone URL and ref.
func cacheKey(src Source) string {
	sum := sha256.Sum256([]byte(src.CloneURL + "\x00" + src.Ref))
	name := meta.NormalizeID(strings.ReplaceAll(src.Name(), "/", "-"))
	if name == "" {
		name = "repo"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	return fmt.Sprintf("%s-%x", name, sum[:8])
}

func isGitRepo(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil && info.IsDir()
}

// cloneGit performs a shallow clone and returns the checked-out commit.
func cloneGit(ctx context.Context, src Source, dest string, gitBinary string) (string, error) {
	if gitBinary == "" {
		gitBinary = "git"
	}
	if _, err := exec.LookPath(gitBinary); err != nil {
		return "", fmt.Errorf("git is required to fetch %s: install git and retry", redactURL(src.CloneURL))
	}
	run := func(args ...string) error {
		cmd := exec.CommandContext(ctx, gitBinary, args...)
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			msg := redactText(strings.TrimSpace(stderr.String()))
			if msg == "" {
				return fmt.Errorf("git %s: %w", args[0], err)
			}
			return fmt.Errorf("git %s: %w: %s", args[0], err, msg)
		}
		return nil
	}
	if src.Ref == "" {
		if err := run("clone", "--depth", "1", "--single-branch", src.CloneURL, dest); err != nil {
			return "", err
		}
	} else {
		if err := run("init", "-q", dest); err != nil {
			return "", err
		}
		if err := run("-C", dest, "remote", "add", "origin", src.CloneURL); err != nil {
			return "", err
		}
		if err := run("-C", dest, "fetch", "--depth", "1", "origin", src.Ref); err != nil {
			return "", err
		}
		if err := run("-C", dest, "checkout", "-q", "--detach", "FETCH_HEAD"); err != nil {
			return "", err
		}
	}
	return gitRevision(ctx, dest, gitBinary)
}

func gitRevision(ctx context.Context, dir, gitBinary string) (string, error) {
	if gitBinary == "" {
		gitBinary = "git"
	}
	out, err := exec.CommandContext(ctx, gitBinary, "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("resolve git revision: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

var credentialRE = regexp.MustCompile(`://[^/@\s]+@`)

// redactText strips userinfo credentials from free-form command output.
func redactText(s string) string {
	return credentialRE.ReplaceAllString(s, "://***@")
}

// redactURL removes credentials from a URL before it is printed.
func redactURL(raw string) string {
	return credentialRE.ReplaceAllString(raw, "://***@")
}
