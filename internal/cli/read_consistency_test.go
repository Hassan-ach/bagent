package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/domain"
)

func TestListRejectsInvalidType(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}
	if _, err := runCLIAt(t, dir, "list", "--no-tui", "--type", "bogus"); err == nil || !strings.Contains(err.Error(), "invalid resource type") {
		t.Fatalf("list --type bogus err = %v", err)
	}
}

func TestProfileListEmptyMessages(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "catalog", "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLIAt(t, dir, "profile", "list", "--no-tui"); err != nil || !strings.Contains(out, "No profiles found.") {
		t.Fatalf("empty profile list: %q, %v", out, err)
	}
	writeProfile(t, filepath.Join(dir, "catalog", "profiles"), "small", "Small", "tiny", []string{"alpha"}, nil)
	if out, err := runCLIAt(t, dir, "profile", "list", "--no-tui", "zzz"); err != nil || !strings.Contains(out, "No profiles match.") {
		t.Fatalf("no-match profile list: %q, %v", out, err)
	}
	if out, err := runCLIAt(t, dir, "profile", "list", "--no-tui", "small"); err != nil || !strings.Contains(out, "small") {
		t.Fatalf("matched profile list: %q, %v", out, err)
	}
}

func TestSearchFilterOnly(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "web", "gamma", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "agent-one", domain.TypeAgent)

	out, err := runCLIAt(t, dir, "search", "--tag", "go")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "gamma") || !strings.Contains(out, "agent-one") {
		t.Fatalf("search --tag go = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "search", "--type", "skill", "--tag", "go")
	if err != nil || !strings.Contains(out, "alpha") || strings.Contains(out, "agent-one") {
		t.Fatalf("search --type skill --tag go = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "search", "--type", "skill", "--category", "web")
	if err != nil || !strings.Contains(out, "gamma") || strings.Contains(out, "alpha") {
		t.Fatalf("search --type skill --category web = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "search", "--tag", "nope")
	if err != nil || !strings.Contains(out, "No resources match.") {
		t.Fatalf("search --tag nope = %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "search", "--json", "--type", "agent")
	if err != nil {
		t.Fatalf("search --json --type agent = %q, %v", out, err)
	}
	var rows []map[string]interface{}
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("search --json = %q: %v", out, err)
	}
	if len(rows) != 1 || rows[0]["id"] != "agent-one" {
		t.Fatalf("search --json rows = %+v", rows)
	}
	if score, ok := rows[0]["score"].(float64); !ok || score != 0 {
		t.Fatalf("score = %v", rows[0]["score"])
	}
	out, err = runCLIAt(t, dir, "search", "--json", "--tag", "nope")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("search --json no match = %q, %v", out, err)
	}
	if _, err := runCLIAt(t, dir, "search"); err == nil || !strings.Contains(err.Error(), "needs a query or filters") {
		t.Fatalf("search without query/filters err = %v", err)
	}
}
