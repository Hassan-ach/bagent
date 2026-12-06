package search

import (
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		fields []string
		want   bool
	}{
		{"empty query", "", []string{"anything"}, true},
		{"single token", "go", []string{"golang-patterns", "idiomatic Go"}, true},
		{"case insensitive", "GOLANG", []string{"golang-patterns"}, true},
		{"all tokens required", "go testing", []string{"golang-testing", "Go tests"}, true},
		{"one token missing", "go rust", []string{"golang-testing"}, false},
		{"token across fields", "reviewer go", []string{"go-reviewer", "reviews Go code"}, true},
		{"no match", "python", []string{"golang-patterns"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Match(tt.query, tt.fields...); got != tt.want {
				t.Fatalf("Match(%q, %v) = %v, want %v", tt.query, tt.fields, got, tt.want)
			}
		})
	}
}

func TestScore(t *testing.T) {
	exact := Score("planner", "planner", "plans work")
	prefix := Score("plan", "planner", "plans work")
	substring := Score("work", "planner", "plans work")
	if !(exact > prefix && prefix > substring) {
		t.Fatalf("scores should rank exact > prefix > substring: %d %d %d", exact, prefix, substring)
	}
	if Score("", "planner") != 0 {
		t.Fatal("empty query should score 0")
	}
}

func TestFilterStrings(t *testing.T) {
	items := []string{"golang-patterns", "golang-testing", "rust-patterns"}
	got := FilterStrings(items, "golang")
	want := []string{"golang-patterns", "golang-testing"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("filter = %v, want %v", got, want)
	}
	all := FilterStrings(items, "")
	if len(all) != len(items) {
		t.Fatalf("empty query should keep everything: %v", all)
	}
	if len(FilterStrings(items, "nothing")) != 0 {
		t.Fatal("expected no matches")
	}
}
