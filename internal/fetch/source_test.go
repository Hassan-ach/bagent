package fetch

import "testing"

func TestParseURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Source
	}{
		{
			name: "github repo",
			in:   "https://github.com/o/r",
			want: Source{Raw: "https://github.com/o/r", Host: "github.com", Owner: "o", Repo: "r", CloneURL: "https://github.com/o/r.git"},
		},
		{
			name: "github tree",
			in:   "https://github.com/o/r/tree/dev/skills/x",
			want: Source{Raw: "https://github.com/o/r/tree/dev/skills/x", Host: "github.com", Owner: "o", Repo: "r", Ref: "dev", Path: "skills/x", CloneURL: "https://github.com/o/r.git"},
		},
		{
			name: "github blob",
			in:   "https://github.com/o/r/blob/main/a/b.md",
			want: Source{Raw: "https://github.com/o/r/blob/main/a/b.md", Host: "github.com", Owner: "o", Repo: "r", Ref: "main", Path: "a/b.md", CloneURL: "https://github.com/o/r.git"},
		},
		{
			name: "gitlab nested group",
			in:   "https://gitlab.com/g/sub/r/-/tree/main/x",
			want: Source{Raw: "https://gitlab.com/g/sub/r/-/tree/main/x", Host: "gitlab.com", Owner: "g/sub", Repo: "r", Ref: "main", Path: "x", CloneURL: "https://gitlab.com/g/sub/r.git"},
		},
		{
			name: "scp git",
			in:   "git@github.com:o/r.git",
			want: Source{Raw: "git@github.com:o/r.git", Host: "github.com", Owner: "o", Repo: "r", CloneURL: "git@github.com:o/r.git"},
		},
		{
			name: "ssh scheme",
			in:   "ssh://git@example.com/o/r.git",
			want: Source{Raw: "ssh://git@example.com/o/r.git", Host: "example.com", Owner: "o", Repo: "r", CloneURL: "ssh://git@example.com/o/r.git"},
		},
		{
			name: "file scheme",
			in:   "file:///tmp/repo.git",
			want: Source{Raw: "file:///tmp/repo.git", Host: "file", Owner: "tmp", Repo: "repo", CloneURL: "file:///tmp/repo.git"},
		},
		{
			name: "generic git host",
			in:   "https://git.example.com/team/repo.git",
			want: Source{Raw: "https://git.example.com/team/repo.git", Host: "git.example.com", Owner: "team", Repo: "repo", CloneURL: "https://git.example.com/team/repo.git"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseURL(tt.in)
			if err != nil {
				t.Fatalf("ParseURL(%q): %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("ParseURL(%q)\n got %+v\nwant %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseURLInvalid(t *testing.T) {
	for _, in := range []string{
		"",
		"https://github.com/only-owner",
		"https://github.com/o/r/issues/1",
		"https://raw.githubusercontent.com/o/r/main/SKILL.md",
		"https://example.com/plain/file.md",
		"ftp://example.com/repo.git",
		"git@github.com",
	} {
		if _, err := ParseURL(in); err == nil {
			t.Errorf("ParseURL(%q) expected an error", in)
		}
	}
}

func TestSourceName(t *testing.T) {
	src, err := ParseURL("https://github.com/o/r")
	if err != nil {
		t.Fatal(err)
	}
	if got := src.Name(); got != "github.com:o/r" {
		t.Fatalf("Name() = %q", got)
	}
	if got := (Source{Host: "host"}).Name(); got != "host" {
		t.Fatalf("Name() = %q", got)
	}
	if got := (Source{}).Name(); got != "remote" {
		t.Fatalf("Name() = %q", got)
	}
}
