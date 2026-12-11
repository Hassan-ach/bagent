// Package fetch clones remote repositories and turns the agent resources
// found inside them (skills, agents, commands, rules, hooks, scripts, ...)
// into canonical bagent catalog resources.
package fetch

import (
	"fmt"
	"net/url"
	"strings"
)

// Source is a parsed repository link.
type Source struct {
	Raw      string // original input
	Host     string
	Owner    string
	Repo     string
	Ref      string // branch, tag or commit from the link; empty means default branch
	Path     string // optional subtree from a tree/blob link
	CloneURL string // URL handed to git clone
}

// ParseURL parses a repository link into a Source.
func ParseURL(raw string) (Source, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Source{}, fmt.Errorf("empty url")
	}
	src := Source{Raw: raw}

	// scp-like git address: git@host:owner/repo.git
	if strings.HasPrefix(raw, "git@") && !strings.Contains(raw, "://") {
		rest := strings.TrimPrefix(raw, "git@")
		host, p, ok := strings.Cut(rest, ":")
		if !ok || host == "" || p == "" {
			return Source{}, fmt.Errorf("invalid git url %q: want git@host:owner/repo", raw)
		}
		src.Host, src.CloneURL = strings.ToLower(host), raw
		src.Owner, src.Repo = splitOwnerRepo(p)
		return src, nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return Source{}, fmt.Errorf("invalid url %q: %w", raw, err)
	}
	if u.Scheme == "" {
		return Source{}, fmt.Errorf("invalid url %q: want https://host/owner/repo, git@host:owner/repo or a git/ssh URL", raw)
	}
	switch strings.ToLower(u.Scheme) {
	case "ssh", "git", "file":
		src.Host, src.CloneURL = strings.ToLower(u.Hostname()), raw
		if u.Scheme == "file" {
			src.Host = "file"
		}
		src.Owner, src.Repo = splitOwnerRepo(u.Path)
		return src, nil
	case "http", "https":
	default:
		return Source{}, fmt.Errorf("unsupported url scheme %q (use https, ssh or git)", u.Scheme)
	}

	host := strings.ToLower(u.Hostname())
	segs := splitPath(u.Path)
	switch host {
	case "github.com", "www.github.com":
		return parseGitHub(src, segs)
	case "gitlab.com", "www.gitlab.com":
		return parseGitLab(src, segs)
	}
	if strings.HasSuffix(u.Path, ".git") && len(segs) >= 2 {
		src.Host, src.CloneURL = host, raw
		src.Owner, src.Repo = splitOwnerRepo(u.Path)
		return src, nil
	}
	return Source{}, fmt.Errorf("unsupported link %q: use a GitHub/GitLab repository, a .git URL, or an ssh address", raw)
}

// Name returns a provenance name such as "github.com:owner/repo".
func (s Source) Name() string {
	host := s.Host
	if host == "" {
		host = "remote"
	}
	id := s.Repo
	if s.Owner != "" {
		id = s.Owner + "/" + s.Repo
	}
	if id == "" {
		return host
	}
	return host + ":" + id
}

func parseGitHub(src Source, segs []string) (Source, error) {
	if len(segs) < 2 {
		return Source{}, fmt.Errorf("invalid GitHub url %q: want https://github.com/owner/repo", src.Raw)
	}
	src.Host = "github.com"
	src.Owner, src.Repo = segs[0], trimGit(segs[1])
	src.CloneURL = fmt.Sprintf("https://github.com/%s/%s.git", src.Owner, src.Repo)
	switch {
	case len(segs) == 2:
	case len(segs) >= 4 && segs[2] == "tree":
		src.Ref, src.Path = segs[3], strings.Join(segs[4:], "/")
	case len(segs) >= 4 && (segs[2] == "blob" || segs[2] == "raw"):
		src.Ref, src.Path = segs[3], strings.Join(segs[4:], "/")
	default:
		return Source{}, fmt.Errorf("unsupported GitHub url %q: use a repository, tree or blob link", src.Raw)
	}
	return src, nil
}

func parseGitLab(src Source, segs []string) (Source, error) {
	// GitLab groups can nest; everything before the optional "/-/" marker is
	// the group path plus the repository.
	marker := -1
	for i, s := range segs {
		if s == "-" {
			marker = i
			break
		}
	}
	repoSegs := segs
	if marker >= 0 {
		repoSegs = segs[:marker]
	}
	if len(repoSegs) < 2 {
		return Source{}, fmt.Errorf("invalid GitLab url %q: want https://gitlab.com/group/repo", src.Raw)
	}
	src.Host = "gitlab.com"
	src.Repo = trimGit(repoSegs[len(repoSegs)-1])
	src.Owner = strings.Join(repoSegs[:len(repoSegs)-1], "/")
	src.CloneURL = fmt.Sprintf("https://gitlab.com/%s/%s.git", src.Owner, src.Repo)
	if marker >= 0 && marker+2 < len(segs) && (segs[marker+1] == "tree" || segs[marker+1] == "blob" || segs[marker+1] == "raw") {
		src.Ref, src.Path = segs[marker+2], strings.Join(segs[marker+3:], "/")
	}
	return src, nil
}

func splitPath(p string) []string {
	var out []string
	for _, s := range strings.Split(p, "/") {
		if s != "" && s != "." {
			out = append(out, s)
		}
	}
	return out
}

func splitOwnerRepo(p string) (string, string) {
	segs := splitPath(p)
	if len(segs) == 0 {
		return "", ""
	}
	repo := trimGit(segs[len(segs)-1])
	return strings.Join(segs[:len(segs)-1], "/"), repo
}

func trimGit(s string) string { return strings.TrimSuffix(s, ".git") }
