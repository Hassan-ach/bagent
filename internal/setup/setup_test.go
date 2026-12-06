package setup

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testFacets() Facets {
	return Facets{
		Languages:  map[string][]string{"go": {"golang-patterns", "golang-testing"}, "rust": {"rust-patterns", "golang-patterns"}},
		Strategies: map[string][]string{"tdd": {"tdd-workflow", "tdd-guide"}, "arch": {"hexagonal-architecture"}},
	}
}

func testBaseline() Baseline {
	return Baseline{Resources: []string{"git-workflow", "code-review"}}
}

func TestWriteAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "facets.yaml")
	if err := os.WriteFile(path, []byte("languages:\n  go: [a]\nstrategies:\n  tdd: [b]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := LoadFacets(filepath.Join(dir, "missing.yaml"), path)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Languages["go"]) != 1 || len(f.Strategies["tdd"]) != 1 {
		t.Fatalf("facets = %+v", f)
	}
	if _, err := LoadFacets(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Fatal("expected error when no facets file exists")
	}
	bad := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(bad, []byte("languages: [not-a-map\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFacets(bad); err == nil {
		t.Fatal("expected parse error")
	}
	b, err := LoadBaseline(filepath.Join(dir, "missing.yaml"))
	if err != nil || len(b.Resources) != 0 {
		t.Fatalf("missing baseline = %+v, %v", b, err)
	}
	if _, err := LoadBaseline(bad); err == nil {
		t.Fatal("expected baseline parse error")
	}
}

func TestLanguageAndStrategyNames(t *testing.T) {
	f := testFacets()
	if got := strings.Join(f.LanguageNames(), ","); got != "go,rust" {
		t.Fatalf("languages = %s", got)
	}
	if got := strings.Join(f.StrategyNames(), ","); got != "arch,tdd" {
		t.Fatalf("strategies = %s", got)
	}
}

func TestPlan(t *testing.T) {
	f := testFacets()
	b := testBaseline()
	tests := []struct {
		name string
		sel  Selection
		want []string
	}{
		{"baseline only", Selection{IncludeBaseline: true}, []string{"git-workflow", "code-review"}},
		{"languages", Selection{Languages: []string{"go"}}, []string{"golang-patterns", "golang-testing"}},
		{"baseline and strategies", Selection{IncludeBaseline: true, Strategies: []string{"tdd"}}, []string{"git-workflow", "code-review", "tdd-workflow", "tdd-guide"}},
		{"dedupe across facets", Selection{Languages: []string{"go", "rust"}}, []string{"golang-patterns", "golang-testing", "rust-patterns"}},
		{"no baseline", Selection{IncludeBaseline: false, Languages: []string{"rust"}}, []string{"rust-patterns", "golang-patterns"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Plan(f, b, tt.sel)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Fatalf("plan = %v, want %v", got, tt.want)
			}
		})
	}
	if _, err := Plan(f, b, Selection{Languages: []string{"cobol"}}); err == nil || !strings.Contains(err.Error(), "language:cobol") {
		t.Fatalf("expected unknown selection error, got %v", err)
	}
}

func TestPrompt(t *testing.T) {
	f := testFacets()
	var out bytes.Buffer
	sel, err := Prompt(strings.NewReader("1,rust\n2\nn\n"), &out, f, Selection{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(sel.Languages, ",") != "go,rust" {
		t.Fatalf("languages = %v", sel.Languages)
	}
	if strings.Join(sel.Strategies, ",") != "tdd" {
		t.Fatalf("strategies = %v", sel.Strategies)
	}
	if sel.IncludeBaseline {
		t.Fatal("baseline should be disabled")
	}
	if !strings.Contains(out.String(), "1) go") || !strings.Contains(out.String(), "Strategies") {
		t.Fatalf("prompt output = %q", out.String())
	}
}

func TestPromptDefaultsAndErrors(t *testing.T) {
	f := testFacets()
	var out bytes.Buffer
	sel, err := Prompt(strings.NewReader("\n\ny\n"), &out, f, Selection{Languages: []string{"rust"}, Strategies: []string{"tdd"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(sel.Languages, ",") != "rust" || strings.Join(sel.Strategies, ",") != "tdd" || !sel.IncludeBaseline {
		t.Fatalf("selection = %+v", sel)
	}
	if _, err := Prompt(strings.NewReader("99\n"), &out, f, Selection{}); err == nil {
		t.Fatal("expected invalid choice error")
	}
	if _, err := Prompt(strings.NewReader("cobol\n"), &out, f, Selection{}); err == nil {
		t.Fatal("expected unknown choice error")
	}
}
