package fetch

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// CloneOptions controls a repository clone.
type CloneOptions struct {
	Ref       string // overrides the ref from the link
	GitBinary string // empty means "git" from PATH
}

// CloneResult is a shallow clone in a temporary directory owned by the caller.
type CloneResult struct {
	Source   Source
	Dir      string
	Revision string
}

// Cleanup removes the temporary clone.
func (r CloneResult) Cleanup() {
	if r.Dir != "" {
		_ = os.RemoveAll(r.Dir)
	}
}

// Clone shallow-clones the repository behind rawURL into a temp directory.
func Clone(ctx context.Context, rawURL string, opts CloneOptions) (CloneResult, error) {
	src, err := ParseURL(rawURL)
	if err != nil {
		return CloneResult{}, err
	}
	if ref := strings.TrimSpace(opts.Ref); ref != "" {
		src.Ref = ref
	}
	dir, err := os.MkdirTemp("", "bagent-fetch-*")
	if err != nil {
		return CloneResult{}, fmt.Errorf("create temp dir: %w", err)
	}
	rev, err := cloneGit(ctx, src, dir, opts.GitBinary)
	if err != nil {
		_ = os.RemoveAll(dir)
		return CloneResult{}, err
	}
	return CloneResult{Source: src, Dir: dir, Revision: rev}, nil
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
	out, err := exec.CommandContext(ctx, gitBinary, "-C", dest, "rev-parse", "HEAD").Output()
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
