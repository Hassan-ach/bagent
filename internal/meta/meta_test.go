package meta

import (
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	fields, body, err := Split([]byte("---\nname: demo\ndescription: a demo\n---\n\n# Body\n"))
	if err != nil {
		t.Fatal(err)
	}
	if fields["name"] != "demo" || fields["description"] != "a demo" {
		t.Fatalf("fields = %v", fields)
	}
	if body != "# Body\n" {
		t.Fatalf("body = %q", body)
	}
}

func TestSplitNoFrontmatter(t *testing.T) {
	fields, body, err := Split([]byte("# Plain\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) != 0 || body != "# Plain\n" {
		t.Fatalf("fields = %v body = %q", fields, body)
	}
}

func TestSplitErrors(t *testing.T) {
	if _, _, err := Split([]byte("---\nname: open\n")); err == nil || !strings.Contains(err.Error(), "unterminated") {
		t.Fatalf("err = %v, want unterminated", err)
	}
	if _, _, err := Split([]byte("---\nname: [broken\n---\nbody")); err == nil || !strings.Contains(err.Error(), "parse frontmatter") {
		t.Fatalf("err = %v, want parse error", err)
	}
}

func TestSplitLenient(t *testing.T) {
	// Unterminated frontmatter stays part of the body.
	fields, body := SplitLenient([]byte("---\nname: open\n"))
	if len(fields) != 0 || body != "---\nname: open\n" {
		t.Fatalf("fields = %v body = %q", fields, body)
	}
	// Invalid YAML falls back to the line parser.
	fields, body = SplitLenient([]byte("---\nname: demo\ntags: [broken\n---\nbody\n"))
	if fields["name"] != "demo" || body != "body\n" {
		t.Fatalf("fields = %v body = %q", fields, body)
	}
	// Empty frontmatter yields an empty map.
	fields, body = SplitLenient([]byte("---\n\n---\nbody\n"))
	if len(fields) != 0 || body != "body\n" {
		t.Fatalf("fields = %v body = %q", fields, body)
	}
}

func TestFallback(t *testing.T) {
	fields := Fallback("name: demo\nsummary: >\n  folded text\nquoted: \"value\"\n")
	if fields["name"] != "demo" || fields["summary"] != "folded text" || fields["quoted"] != "value" {
		t.Fatalf("fields = %v", fields)
	}
}

func TestName(t *testing.T) {
	tests := map[string]string{
		"---\nname: demo\n---\nbody":     "demo",
		"---\nname: 'quoted'\n---\nbody": "quoted",
		"---\nname:\n  - list\n---\n":    "",
		"no frontmatter":                 "",
	}
	for input, want := range tests {
		if got := Name([]byte(input)); got != want {
			t.Errorf("Name(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeID(t *testing.T) {
	tests := map[string]string{
		"Go Patterns":   "go-patterns",
		"  a__b--c  ":   "a-b-c",
		"Weird/Name.v2": "weird-name-v2",
		"UPPER":         "upper",
		"":              "",
	}
	for in, want := range tests {
		if got := NormalizeID(in); got != want {
			t.Errorf("NormalizeID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHumanize(t *testing.T) {
	tests := map[string]string{
		"golang-patterns":  "Go Patterns",
		"a--b__c":          "A B C",
		"golang":           "Go",
		"":                 "",
		"snake_case_name":  "Snake Case Name",
		"golang_golang_go": "Go Go Go",
	}
	for in, want := range tests {
		if got := Humanize(in); got != want {
			t.Errorf("Humanize(%q) = %q, want %q", in, got, want)
		}
	}
}
