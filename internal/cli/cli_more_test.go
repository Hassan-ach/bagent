package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hassan-ach/bagent/internal/adapters/agentsmd"
	"github.com/Hassan-ach/bagent/internal/adapters/generic"
	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/profile"
)

// runCLIAt runs the CLI with explicit --dir and --catalog flags so tests never
// touch the repository catalog.
func runCLIAt(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	t.Setenv("BAGENT_CONFIG", filepath.Join(t.TempDir(), "config.yaml"))
	var stdout, stderr bytes.Buffer
	// Only pass --catalog explicitly when it exists; otherwise the command
	// exercises the implicit <dir>/catalog default, like a real invocation.
	full := []string{"--dir", dir}
	if _, err := os.Stat(filepath.Join(dir, "catalog")); err == nil {
		full = append(full, "--catalog", filepath.Join(dir, "catalog"))
	}
	full = append(full, args...)
	err := Run(full, &stdout, &stderr, stubAdapter{}, agentsmd.New(), generic.New())
	return stdout.String() + stderr.String(), err
}

func decodeJSON[T any](t *testing.T, text string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("decode JSON %q: %v", text, err)
	}
	return v
}

// writeCatalogResource writes a canonical resource below root/catalog and
// returns its directory. Optional dependencies are recorded in the manifest.
func writeCatalogResource(t *testing.T, root, category, id string, typ domain.ResourceType, deps ...string) string {
	t.Helper()
	bodyName := "SKILL.md"
	if typ != domain.TypeSkill {
		bodyName = id + ".md"
	}
	dir := filepath.Join(root, "catalog", filepath.FromSlash(category), typ.Plural(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "id: %s\nname: %s\nversion: 0.1.0\ntype: %s\ncategory: %s\ndescription: test %s\ntags: [go]\nfiles:\n  - %s\ncompatibility:\n  harnesses:\n    - name: stub\n      strategy: native\n",
		id, id, typ, category, id, bodyName)
	if len(deps) > 0 {
		b.WriteString("dependencies:\n")
		for _, dep := range deps {
			fmt.Fprintf(&b, "  - id: %s\n", dep)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, bodyName), []byte("# "+id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func writeProfile(t *testing.T, dir, id, name, description string, resources, extends []string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "id: %s\nname: %s\ndescription: %s\n", id, name, description)
	if len(resources) > 0 {
		b.WriteString("resources:\n")
		for _, r := range resources {
			fmt.Fprintf(&b, "  - %s\n", r)
		}
	}
	if len(extends) > 0 {
		b.WriteString("extends:\n")
		for _, e := range extends {
			fmt.Fprintf(&b, "  - %s\n", e)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBrowseFiltersAndJSON(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "testing", "beta", domain.TypeAgent)
	writeCatalogResource(t, dir, "general", "gamma", domain.TypeSkill)

	out, err := runCLIAt(t, dir, "browse")
	if err != nil {
		t.Fatalf("browse: %q, %v", out, err)
	}
	for _, want := range []string{"alpha", "beta", "gamma", "general:", "testing:"} {
		if !strings.Contains(out, want) {
			t.Errorf("browse output missing %q: %q", want, out)
		}
	}

	out, err = runCLIAt(t, dir, "browse", "--type", "skill")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "gamma") || strings.Contains(out, "beta") {
		t.Fatalf("browse --type skill: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "browse", "--type", "agents")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Fatalf("browse --type agents: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "browse", "--category", "testing")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Fatalf("browse --category: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "browse", "--json")
	if err != nil {
		t.Fatalf("browse --json: %q, %v", out, err)
	}
	rows := decodeJSON[[]map[string]interface{}](t, out)
	if len(rows) != 3 {
		t.Fatalf("browse --json rows = %d, want 3: %q", len(rows), out)
	}
	for _, key := range []string{"id", "name", "version", "type", "category", "description", "tags"} {
		if _, ok := rows[0][key]; !ok {
			t.Errorf("browse JSON row missing %q: %v", key, rows[0])
		}
	}
}

func TestBrowseEmptyAndInvalidType(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "browse")
	if err != nil || !strings.Contains(out, "Catalog is empty") {
		t.Fatalf("browse empty: %q, %v", out, err)
	}

	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	out, err = runCLIAt(t, dir, "browse", "--category", "no-such-category")
	if err != nil || !strings.Contains(out, "No resources match") {
		t.Fatalf("browse filtered empty: %q, %v", out, err)
	}

	_, err = runCLIAt(t, dir, "browse", "--type", "bogus")
	if err == nil {
		t.Fatal("browse --type bogus should fail")
	}
}

func TestSearchFiltersJSONAndNoMatches(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "testing", "beta", domain.TypeAgent)

	cases := []struct {
		name    string
		args    []string
		want    string
		notWant string
	}{
		{"plain", []string{"search", "alpha"}, "alpha", ""},
		{"type match", []string{"search", "beta", "--type", "agents"}, "beta", "alpha"},
		{"type miss", []string{"search", "alpha", "--type", "agent"}, "No resources match", ""},
		{"category match", []string{"search", "beta", "--category", "testing"}, "beta", "alpha"},
		{"category miss", []string{"search", "beta", "--category", "general"}, "No resources match", ""},
		{"tag match", []string{"search", "alpha", "--tag", "go"}, "alpha", ""},
		{"tag miss", []string{"search", "alpha", "--tag", "nope"}, "No resources match", ""},
		{"no matches", []string{"search", "zzz"}, "No resources match", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runCLIAt(t, dir, tc.args...)
			if err != nil {
				t.Fatalf("%v: %q, %v", tc.args, out, err)
			}
			if !strings.Contains(out, tc.want) {
				t.Errorf("%v output missing %q: %q", tc.args, tc.want, out)
			}
			if tc.notWant != "" && strings.Contains(out, tc.notWant) {
				t.Errorf("%v output should not contain %q: %q", tc.args, tc.notWant, out)
			}
		})
	}

	out, err := runCLIAt(t, dir, "search", "alpha", "--json")
	if err != nil {
		t.Fatalf("search --json: %q, %v", out, err)
	}
	rows := decodeJSON[[]map[string]interface{}](t, out)
	if len(rows) != 1 || rows[0]["id"] != "alpha" || rows[0]["type"] != "skill" || rows[0]["category"] != "general" {
		t.Fatalf("search --json rows = %v", rows)
	}
	if score, ok := rows[0]["score"].(float64); !ok || score <= 0 {
		t.Fatalf("search --json score = %v", rows[0]["score"])
	}

	out, err = runCLIAt(t, dir, "search", "zzz", "--json")
	if err != nil || strings.TrimSpace(out) != "[]" {
		t.Fatalf("search --json no matches: %q, %v", out, err)
	}

	if _, err := runCLIAt(t, dir, "search", "alpha", "--type", "bogus"); err == nil {
		t.Fatal("search --type bogus should fail")
	}
	if _, err := runCLIAt(t, dir, "search"); err == nil {
		t.Fatal("search without query should fail")
	}
}

func TestCatalogItemsIncludeSearchMetadata(t *testing.T) {
	res := []domain.Resource{{
		Manifest: domain.Manifest{
			ID: "alpha", Name: "Alpha Skill", Description: "does zebra things",
			Category: "general", Type: domain.TypeSkill, Tags: []string{"go"},
		},
	}}
	items := catalogItems(res, map[string]bool{"alpha": true})
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].ID != "alpha" {
		t.Errorf("id = %q", items[0].ID)
	}
	if !strings.Contains(items[0].Label, "alpha") || !strings.Contains(items[0].Label, "installed") {
		t.Errorf("label = %q", items[0].Label)
	}
	for _, want := range []string{"Alpha Skill", "zebra", "go"} {
		if !strings.Contains(items[0].Search, want) {
			t.Errorf("search metadata missing %q: %q", want, items[0].Search)
		}
	}
}

func TestInstalledItemsSearchMetadata(t *testing.T) {
	rows := []installedRow{{ID: "alpha", Version: "1.2.0", Type: "skill", Category: "general"}}
	items := installedItems(rows)
	if len(items) != 1 || items[0].ID != "alpha" {
		t.Fatalf("items = %v", items)
	}
	for _, want := range []string{"alpha", "1.2.0", "skill", "general"} {
		if !strings.Contains(items[0].Label, want) {
			t.Errorf("label missing %q: %q", want, items[0].Label)
		}
		if !strings.Contains(items[0].Search, want) {
			t.Errorf("search missing %q: %q", want, items[0].Search)
		}
	}
}

func TestProfileItemsSearchMetadata(t *testing.T) {
	pmap := map[string]profile.Profile{
		"base": {ID: "base", Name: "Base", Description: "core setup", Resources: []string{"alpha"}},
	}
	items := profileItems(pmap, []string{"base"})
	if len(items) != 1 || items[0].ID != "base" {
		t.Fatalf("items = %v", items)
	}
	for _, want := range []string{"base", "Base", "core setup", "alpha"} {
		if !strings.Contains(items[0].Search, want) {
			t.Errorf("search missing %q: %q", want, items[0].Search)
		}
	}
	if !strings.Contains(items[0].Label, "core setup") {
		t.Errorf("label = %q", items[0].Label)
	}
}

func TestListFiltersJSONAndEmpty(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "testing", "beta", domain.TypeAgent)

	out, err := runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "No resources installed") {
		t.Fatalf("empty list: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--json")
	if err != nil {
		t.Fatalf("empty list --json: %q, %v", out, err)
	}
	if rows := decodeJSON[[]map[string]interface{}](t, out); len(rows) != 0 {
		t.Fatalf("empty list --json rows = %v", rows)
	}

	out, err = runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "beta", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") {
		t.Fatalf("list: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "list", "--type", "skill")
	if err != nil || !strings.Contains(out, "alpha") || strings.Contains(out, "beta") {
		t.Fatalf("list --type skill: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--type", "agents")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Fatalf("list --type agents: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--category", "testing")
	if err != nil || !strings.Contains(out, "beta") || strings.Contains(out, "alpha") {
		t.Fatalf("list --category testing: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list", "--category", "general")
	if err != nil || !strings.Contains(out, "alpha") || strings.Contains(out, "beta") {
		t.Fatalf("list --category general: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "list", "--json")
	if err != nil {
		t.Fatalf("list --json: %q, %v", out, err)
	}
	rows := decodeJSON[[]map[string]interface{}](t, out)
	if len(rows) != 2 {
		t.Fatalf("list --json rows = %v", rows)
	}
	for _, key := range []string{"id", "version", "type", "category", "direct"} {
		if _, ok := rows[0][key]; !ok {
			t.Errorf("list JSON row missing %q: %v", key, rows[0])
		}
	}

	// A selected resource that vanished from the catalog is still listed (id/version
	// come from the install manifest); type/category are unknown without the catalog.
	if err := os.RemoveAll(filepath.Join(dir, "catalog", "testing")); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") {
		t.Fatalf("list after catalog removal: %q, %v", out, err)
	}
	if !strings.Contains(out, "-        -") {
		t.Fatalf("missing-catalog row should show unknown type/category:\n%s", out)
	}
}

func TestAddPreviewAndApply(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	out, err := runCLIAt(t, dir, "add", "beta")
	if err != nil || !strings.Contains(out, "Preview only") {
		t.Fatalf("add preview: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "add", "beta", "--yes")
	if err != nil || !strings.Contains(out, "Installed") {
		t.Fatalf("add --yes: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "beta") {
		t.Fatalf("list after add: %q, %v", out, err)
	}

	// Re-adding an installed resource dedupes the selection.
	if out, err := runCLIAt(t, dir, "add", "beta", "--yes"); err != nil {
		t.Fatalf("duplicate add: %q, %v", out, err)
	}
	if _, err := runCLIAt(t, dir, "add", "missing", "--yes"); err == nil {
		t.Fatal("add missing should fail")
	}
}

func TestAddInFreshDir(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)

	// No init and no .agents/config.yaml yet: add must treat the project as empty
	// instead of failing to read a missing config.
	out, err := runCLIAt(t, dir, "add", "alpha", "--yes")
	if err != nil || !strings.Contains(out, "Installed 1 resource") {
		t.Fatalf("add in fresh dir: %q, %v", out, err)
	}
}

func TestRemovePreviewAndApply(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "beta", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	out, err := runCLIAt(t, dir, "remove", "beta")
	if err != nil || !strings.Contains(out, "Preview only") {
		t.Fatalf("remove preview: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "remove", "beta", "--yes")
	if err != nil || !strings.Contains(out, "Removed 1 resource(s)") {
		t.Fatalf("remove --yes: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || strings.Contains(out, "beta") || !strings.Contains(out, "alpha") {
		t.Fatalf("list after remove: %q, %v", out, err)
	}

	// Removing an id that is not installed is a no-op plan.
	out, err = runCLIAt(t, dir, "remove", "missing", "--yes")
	if err != nil {
		t.Fatalf("remove uninstalled: %q, %v", out, err)
	}
}

func TestRemoveBlockedByDependent(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill, "beta")
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	out, err := runCLIAt(t, dir, "remove", "beta", "--yes")
	if err == nil {
		t.Fatalf("remove beta should be blocked: %q", out)
	}
	if !strings.Contains(err.Error(), "cannot remove beta") || !strings.Contains(err.Error(), "required by alpha") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func appendFullResources(t *testing.T, dir, id string, full []string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("full_resources:\n")
	for _, f := range full {
		fmt.Fprintf(&b, "  - %s\n", f)
	}
	f, err := os.OpenFile(filepath.Join(dir, id+".yaml"), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(b.String()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestInitWithProfile(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	profiles := filepath.Join(dir, "catalog", "profiles")
	writeProfile(t, profiles, "base", "Base", "base profile", []string{"alpha", "beta"}, nil)

	out, err := runCLIAt(t, dir, "init", "--profile", "base", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init --profile: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "beta") {
		t.Fatalf("list after init --profile: %q, %v", out, err)
	}

	other := t.TempDir()
	writeCatalogResource(t, other, "general", "alpha", domain.TypeSkill)
	_, err = runCLIAt(t, other, "init", "--profile", "nope", "--no-detect")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("unknown profile should fail: %v", err)
	}
}

func TestInitWithFullProfile(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "gamma", domain.TypeSkill)
	profiles := filepath.Join(dir, "catalog", "profiles")
	writeProfile(t, profiles, "base", "Base", "base profile", []string{"alpha"}, nil)
	appendFullResources(t, profiles, "base", []string{"gamma"})

	out, err := runCLIAt(t, dir, "init", "--profile", "base", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init --profile: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "list")
	if err != nil || !strings.Contains(out, "alpha") || strings.Contains(out, "gamma") {
		t.Fatalf("default init must not install full extras: %q, %v", out, err)
	}

	fullDir := t.TempDir()
	writeCatalogResource(t, fullDir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, fullDir, "general", "gamma", domain.TypeSkill)
	fullProfiles := filepath.Join(fullDir, "catalog", "profiles")
	writeProfile(t, fullProfiles, "base", "Base", "base profile", []string{"alpha"}, nil)
	appendFullResources(t, fullProfiles, "base", []string{"gamma"})

	out, err = runCLIAt(t, fullDir, "profile", "compose", "base", "--full")
	if err != nil || !strings.Contains(out, "gamma") {
		t.Fatalf("profile compose --full: %q, %v", out, err)
	}
	if _, err = runCLIAt(t, fullDir, "init", "--full", "--harness", "stub", "--yes", "--no-detect"); err == nil || !strings.Contains(err.Error(), "--full requires --profile") {
		t.Fatalf("init --full without --profile: %v", err)
	}
	out, err = runCLIAt(t, fullDir, "init", "--profile", "base", "--full", "--harness", "stub", "--yes", "--no-detect")
	if err != nil {
		t.Fatalf("init --profile --full: %q, %v", out, err)
	}
	out, err = runCLIAt(t, fullDir, "list")
	if err != nil || !strings.Contains(out, "alpha") || !strings.Contains(out, "gamma") {
		t.Fatalf("init --full should install extras: %q, %v", out, err)
	}
}

func TestInitNoResources(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "init", "--no-detect")
	if err == nil || !strings.Contains(err.Error(), "nothing selected") {
		t.Fatalf("init without resources: %q, %v", out, err)
	}
}

func TestInitDetection(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--yes=false")
	if err != nil {
		t.Fatalf("init with detection: %q, %v", out, err)
	}
	if !strings.Contains(out, "Detected recommendations") || !strings.Contains(out, "go.mod") {
		t.Fatalf("expected detection output: %q", out)
	}

	out, err = runCLIAt(t, dir, "init", "--resource", "alpha", "--yes=false", "--no-detect")
	if err != nil {
		t.Fatalf("init --no-detect: %q, %v", out, err)
	}
	if strings.Contains(out, "Detected recommendations") {
		t.Fatalf("--no-detect should suppress detection: %q", out)
	}
}

func TestUpdateAndSyncPreviewAndApply(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
	writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
	if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "beta", "--harness", "stub", "--no-agents-md", "--yes", "--no-detect"); err != nil {
		t.Fatalf("init: %q, %v", out, err)
	}

	out, err := runCLIAt(t, dir, "update")
	if err != nil || !strings.Contains(out, "Preview only") {
		t.Fatalf("update preview: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "update", "--yes")
	if err != nil || !strings.Contains(out, "Updated 0 resource(s)") || !strings.Contains(out, "No files changed") {
		t.Fatalf("update --yes: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "update", "alpha")
	if err != nil || !strings.Contains(out, "alpha") {
		t.Fatalf("update alpha: %q, %v", out, err)
	}
	// An unknown id is a typo, not a silent no-op.
	out, err = runCLIAt(t, dir, "update", "zzz")
	if err == nil || !strings.Contains(err.Error(), "zzz") {
		t.Fatalf("update zzz: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "sync")
	if err != nil || !strings.Contains(out, "Preview only") {
		t.Fatalf("sync preview: %q, %v", out, err)
	}
	out, err = runCLIAt(t, dir, "sync", "--yes")
	if err != nil || !strings.Contains(out, "Synchronized 0 resource(s)") || !strings.Contains(out, "No files changed") {
		t.Fatalf("sync --yes: %q, %v", out, err)
	}

	// A missing managed file is repaired and counted as one changed resource.
	managed := filepath.Join(dir, ".agents", "skills", "alpha", "SKILL.md")
	if err := os.Remove(managed); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, dir, "sync", "--yes")
	if err != nil || !strings.Contains(out, "Synchronized 1 resource(s)") || strings.Contains(out, "No files changed") {
		t.Fatalf("sync repair: %q, %v", out, err)
	}
	if _, statErr := os.Stat(managed); statErr != nil {
		t.Fatalf("managed file not restored: %v", statErr)
	}

	// Bumping one of two catalog resources and updating only that id must
	// report one change, not the number of tracked resources.
	manifestPath := filepath.Join(dir, "catalog", "general", "skills", "alpha", "manifest.yaml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	bumped := strings.Replace(string(data), "version: 0.1.0", "version: 0.2.0", 1)
	if bumped == string(data) {
		t.Fatal("fixture version not found")
	}
	if err := os.WriteFile(manifestPath, []byte(bumped), 0o644); err != nil {
		t.Fatal(err)
	}
	// A real catalog update changes content as well, otherwise no file is
	// written and the apply is (correctly) a no-op.
	skillPath := filepath.Join(dir, "catalog", "general", "skills", "alpha", "SKILL.md")
	skillData, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skillPath, append(skillData, []byte("\n<!-- v2 -->\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, dir, "update", "alpha", "--yes")
	if err != nil || !strings.Contains(out, "Updated 1 resource(s)") {
		t.Fatalf("update alpha bump: %q, %v", out, err)
	}
	if strings.Contains(out, "No files changed") {
		t.Fatalf("update alpha bump claimed nothing changed: %q", out)
	}

	// Adapter-only changes (a new harness) are reported instead of
	// "Nothing changed."
	cfgPath := filepath.Join(dir, ".agents", "config.yaml")
	cfgData, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	cfgText := strings.Replace(string(cfgData), "harnesses:\n    - stub", "harnesses:\n    - stub\n    - agentsmd", 1)
	if cfgText == string(cfgData) {
		t.Fatalf("harnesses section not found:\n%s", cfgData)
	}
	if err := os.WriteFile(cfgPath, []byte(cfgText), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, dir, "sync", "--yes")
	if err != nil || strings.Contains(out, "No files changed") || !strings.Contains(out, "harness file(s) updated") {
		t.Fatalf("adapter-only sync: %q, %v", out, err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "AGENTS.md")); statErr != nil {
		t.Fatalf("harness output missing: %v", statErr)
	}
}

func TestExplicitMissingCatalogRejected(t *testing.T) {
	dir := t.TempDir()
	out, err := runCLIAt(t, dir, "browse", "--catalog", filepath.Join(dir, "nope"))
	if err == nil || !strings.Contains(err.Error(), "catalog path") {
		t.Fatalf("explicit missing catalog: %q, %v", out, err)
	}
	// The implicit <dir>/catalog default may be absent.
	if out, err := runCLIAt(t, dir, "list"); err != nil || !strings.Contains(out, "No resources installed") {
		t.Fatalf("implicit missing catalog: %q, %v", out, err)
	}
}

func TestDoctorHealthyAndBroken(t *testing.T) {
	t.Run("healthy", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
			t.Fatalf("init: %q, %v", out, err)
		}
		out, err := runCLIAt(t, dir, "doctor")
		if err != nil || !strings.Contains(out, "OK") {
			t.Fatalf("doctor healthy: %q, %v", out, err)
		}
		out, err = runCLIAt(t, dir, "doctor", "--json")
		if err != nil || strings.TrimSpace(out) != "[]" {
			t.Fatalf("doctor --json healthy: %q, %v", out, err)
		}
	})

	t.Run("missing resource", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
			t.Fatalf("init: %q, %v", out, err)
		}
		if err := os.RemoveAll(filepath.Join(dir, "catalog")); err != nil {
			t.Fatal(err)
		}
		out, err := runCLIAt(t, dir, "doctor")
		if err == nil || !strings.Contains(err.Error(), "doctor found") {
			t.Fatalf("doctor should report missing resource: %q, %v", out, err)
		}
		if !strings.Contains(out, "missing-resource") {
			t.Fatalf("doctor output missing issue: %q", out)
		}
		out, err = runCLIAt(t, dir, "doctor", "--json")
		if err == nil {
			t.Fatalf("doctor --json should still fail on issues: %q", out)
		}
		issues := decodeJSON[[]map[string]interface{}](t, out)
		if len(issues) == 0 || issues[0]["kind"] != "missing-resource" {
			t.Fatalf("doctor --json issues = %v", issues)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
			t.Fatalf("init: %q, %v", out, err)
		}
		if err := os.Remove(filepath.Join(dir, ".agents", "skills", "alpha", "SKILL.md")); err != nil {
			t.Fatal(err)
		}
		out, err := runCLIAt(t, dir, "doctor")
		if err == nil || !strings.Contains(err.Error(), "doctor found") {
			t.Fatalf("doctor should report missing file: %q, %v", out, err)
		}
		if !strings.Contains(out, "missing-file") {
			t.Fatalf("doctor output missing issue: %q", out)
		}
	})

	t.Run("modified file", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
			t.Fatalf("init: %q, %v", out, err)
		}
		path := filepath.Join(dir, ".agents", "skills", "alpha", "SKILL.md")
		if err := os.WriteFile(path, []byte("tampered\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := runCLIAt(t, dir, "doctor")
		if err == nil || !strings.Contains(err.Error(), "doctor found") {
			t.Fatalf("doctor should report modified file: %q, %v", out, err)
		}
		if !strings.Contains(out, "modified-file") {
			t.Fatalf("doctor output missing issue: %q", out)
		}
	})
}

func TestProfileCommands(t *testing.T) {
	dir := t.TempDir()
	profiles := filepath.Join(dir, "catalog", "profiles")
	writeProfile(t, profiles, "base", "Base", "base profile", []string{"alpha", "beta"}, nil)
	appendFullResources(t, profiles, "base", []string{"delta"})
	writeProfile(t, profiles, "extra", "Extra", "extra profile", []string{"beta", "gamma"}, []string{"base"})

	out, err := runCLIAt(t, dir, "profile", "list", "--no-tui")
	if err != nil {
		t.Fatalf("profile list: %q, %v", out, err)
	}
	for _, want := range []string{"base", "extra", "base profile", "extra profile"} {
		if !strings.Contains(out, want) {
			t.Errorf("profile list missing %q: %q", want, out)
		}
	}

	out, err = runCLIAt(t, dir, "profile", "show", "base")
	if err != nil || !strings.Contains(out, "Base: base profile") || !strings.Contains(out, "alpha") {
		t.Fatalf("profile show: %q, %v", out, err)
	}
	if strings.Contains(out, "delta") || !strings.Contains(out, "1 more with --full") {
		t.Errorf("profile show should hint at extras without listing them: %q", out)
	}
	out, err = runCLIAt(t, dir, "profile", "show", "base", "--full")
	if err != nil || !strings.Contains(out, "With --full:") || !strings.Contains(out, "+ delta") {
		t.Fatalf("profile show --full: %q, %v", out, err)
	}

	out, err = runCLIAt(t, dir, "profile", "compose", "extra")
	if err != nil {
		t.Fatalf("profile compose: %q, %v", out, err)
	}
	for _, want := range []string{"alpha", "beta", "gamma"} {
		if !strings.Contains(out, want) {
			t.Errorf("profile compose missing %q: %q", want, out)
		}
	}
	if strings.Count(out, "beta") != 1 {
		t.Errorf("profile compose should dedupe beta: %q", out)
	}

	// Explicitly selected profiles are still deduped against earlier ones.
	out, err = runCLIAt(t, dir, "profile", "compose", "extra", "base")
	if err != nil || strings.Count(out, "beta") != 1 {
		t.Fatalf("profile compose extra base: %q, %v", out, err)
	}

	if _, err := runCLIAt(t, dir, "profile", "show", "nope"); err == nil || !strings.Contains(err.Error(), "profile nope") {
		t.Fatalf("profile show unknown: %v", err)
	}
	if _, err := runCLIAt(t, dir, "profile", "compose", "nope"); err == nil {
		t.Fatal("profile compose unknown should fail")
	}
	if _, err := runCLIAt(t, dir, "profile", "list", "--profiles-dir", filepath.Join(dir, "missing")); err == nil {
		t.Fatal("profile list with missing dir should fail")
	}
}

func TestExportAndImport(t *testing.T) {
	t.Run("export", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		if out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--harness", "stub", "--yes", "--no-detect"); err != nil {
			t.Fatalf("init: %q, %v", out, err)
		}
		dest := filepath.Join(dir, "exported")
		out, err := runCLIAt(t, dir, "export", dest)
		if err != nil {
			t.Fatalf("export: %q, %v", out, err)
		}
		for _, name := range []string{"config.yaml", "manifest.json", "bagent.lock.json"} {
			if !strings.Contains(out, "exported "+name) {
				t.Errorf("export output missing %q: %q", name, out)
			}
			if _, err := os.Stat(filepath.Join(dest, name)); err != nil {
				t.Errorf("exported file %s missing: %v", name, err)
			}
		}

		// There is no project configuration to export: say so instead of
		// silently succeeding.
		empty := t.TempDir()
		out, err = runCLIAt(t, empty, "export", filepath.Join(empty, "out"))
		if err == nil || !strings.Contains(err.Error(), "not a bagent workspace") {
			t.Fatalf("export empty project: %q, %v", out, err)
		}
	})

	t.Run("import", func(t *testing.T) {
		dir := t.TempDir()
		src := filepath.Join(dir, "src")
		if err := os.MkdirAll(src, 0o755); err != nil {
			t.Fatal(err)
		}
		skill := filepath.Join(src, "SKILL.md")
		if err := os.WriteFile(skill, []byte("---\nname: imported-skill\ndescription: imported skill\ntags:\n  - go\n---\n# body\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		agent := filepath.Join(src, "agent.md")
		if err := os.WriteFile(agent, []byte("---\nname: imported-agent\ndescription: imported agent\ntools:\n  - read\n---\n# agent\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		command := filepath.Join(src, "command.md")
		if err := os.WriteFile(command, []byte("---\nname: imported-command\n---\n# command\n"), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := runCLIAt(t, dir, "import", skill, "--type", "skill", "--category", "custom")
		if err != nil || !strings.Contains(out, "imported imported-skill") {
			t.Fatalf("import skill: %q, %v", out, err)
		}
		// Re-importing into the same target replaces it with the new content.
		if err := os.WriteFile(skill, []byte("---\nname: imported-skill\ndescription: replaced skill\n---\n# replaced\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err = runCLIAt(t, dir, "import", skill, "--type", "skill", "--category", "custom")
		if err != nil || !strings.Contains(out, "replaced imported-skill") {
			t.Fatalf("re-import skill: %q, %v", out, err)
		}
		out, err = runCLIAt(t, dir, "browse", "--json")
		if err != nil || !strings.Contains(out, `"description": "replaced skill"`) {
			t.Fatalf("re-import did not replace content: %q, %v", out, err)
		}
		out, err = runCLIAt(t, dir, "import", agent, "--type", "agent", "--category", "custom")
		if err != nil || !strings.Contains(out, "imported imported-agent") {
			t.Fatalf("import agent: %q, %v", out, err)
		}
		out, err = runCLIAt(t, dir, "import", command, "--type", "command", "--category", "custom")
		if err != nil || !strings.Contains(out, "imported imported-command") {
			t.Fatalf("import command: %q, %v", out, err)
		}
		// The default type is skill.
		out, err = runCLIAt(t, dir, "import", skill, "--category", "custom")
		if err != nil || !strings.Contains(out, "replaced imported-skill") {
			t.Fatalf("import default type: %q, %v", out, err)
		}

		out, err = runCLIAt(t, dir, "browse", "--category", "custom")
		if err != nil || !strings.Contains(out, "imported-skill") {
			t.Fatalf("browse imported: %q, %v", out, err)
		}

		_, err = runCLIAt(t, dir, "import", skill, "--type", "bogus")
		if err == nil || !strings.Contains(err.Error(), "unsupported import type") {
			t.Fatalf("unsupported import type: %v", err)
		}

		// The same id must not be created under a different type/category.
		_, err = runCLIAt(t, dir, "import", agent, "--type", "skill", "--category", "custom")
		if err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("cross-type duplicate: %v", err)
		}
		_, err = runCLIAt(t, dir, "import", skill, "--category", "other")
		if err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("cross-category duplicate: %v", err)
		}
		// Duplicates inside one invocation are rejected too, by id rather
		// than by path.
		dupA := filepath.Join(src, "dup-a.md")
		dupB := filepath.Join(src, "dup-b.md")
		for _, f := range []string{dupA, dupB} {
			if err := os.WriteFile(f, []byte("---\nname: dup-skill\n---\n# dup\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		_, err = runCLIAt(t, dir, "import", dupA, dupB, "--category", "batch")
		if err == nil || !strings.Contains(err.Error(), "duplicate resource id") {
			t.Fatalf("in-batch duplicate: %v", err)
		}
		// A rejected batch must not leave partial writes behind.
		if out, err := runCLIAt(t, dir, "browse", "--search=dup-skill"); err != nil || strings.Contains(out, "dup-skill") {
			t.Fatalf("partial batch import: %q, %v", out, err)
		}
		// A target directory that holds a different resource is never
		// overwritten.
		squatter := writeCatalogResource(t, dir, "collide", "squatter", domain.TypeSkill)
		if err := os.Rename(squatter, filepath.Join(filepath.Dir(squatter), "wanted")); err != nil {
			t.Fatal(err)
		}
		wanted := filepath.Join(src, "wanted.md")
		if err := os.WriteFile(wanted, []byte("---\nname: wanted\n---\n# wanted\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = runCLIAt(t, dir, "import", wanted, "--category", "collide")
		if err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
			t.Fatalf("identity guard: %v", err)
		}
		// An id that would escape its category is rejected by the id pattern.
		evil := filepath.Join(src, "evil.md")
		if err := os.WriteFile(evil, []byte("---\nname: ../../evil\n---\n# evil\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = runCLIAt(t, dir, "import", evil)
		if err == nil || !strings.Contains(err.Error(), "must match") || !strings.Contains(err.Error(), "../../evil") {
			t.Fatalf("id traversal: %v", err)
		}
		// Ids must be a single path element.
		dot := filepath.Join(src, "dot.md")
		if err := os.WriteFile(dot, []byte("---\nname: .\n---\n# dot\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = runCLIAt(t, dir, "import", dot, "--category", "dotcat")
		if err == nil || !strings.Contains(err.Error(), "must match") {
			t.Fatalf("dot id: %v", err)
		}
		// Ids must satisfy the catalog-wide pattern.
		badID := filepath.Join(src, "bad-id.md")
		if err := os.WriteFile(badID, []byte("---\nname: Bad_ID\n---\n# bad\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err = runCLIAt(t, dir, "import", badID)
		if err == nil || !strings.Contains(err.Error(), "must match") {
			t.Fatalf("bad id: %v", err)
		}
		// The catalog must remain valid after all rejections.
		if out, err := runCLIAt(t, dir, "validate"); err != nil || !strings.Contains(out, "OK") {
			t.Fatalf("validate after import: %q, %v", out, err)
		}
	})
}

func TestValidateResourceDir(t *testing.T) {
	dir := t.TempDir()
	resDir := writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)

	out, err := runCLIAt(t, dir, "validate", resDir)
	if err != nil || !strings.Contains(out, "OK: alpha") {
		t.Fatalf("validate resource dir: %q, %v", out, err)
	}

	badIDDir := writeCatalogResource(t, dir, "general", "Bad_ID", domain.TypeSkill)
	if _, err := runCLIAt(t, dir, "validate", badIDDir); err == nil || !strings.Contains(err.Error(), "must match") {
		t.Fatalf("validate bad id: %v", err)
	}

	_, err = runCLIAt(t, dir, "validate", filepath.Join(dir, "missing"))
	if err == nil || !strings.Contains(err.Error(), "manifest.yaml") {
		t.Fatalf("validate missing dir: %v", err)
	}

	badDir := filepath.Join(dir, "bad")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "manifest.yaml"), []byte("id: broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = runCLIAt(t, dir, "validate", badDir)
	if err == nil || !strings.Contains(err.Error(), "invalid manifest") {
		t.Fatalf("validate invalid manifest: %v", err)
	}

	empty := t.TempDir()
	out, err = runCLIAt(t, empty, "validate")
	if err != nil || !strings.Contains(out, "OK: 0 resource(s) validated") {
		t.Fatalf("validate empty catalog: %q, %v", out, err)
	}

	withProfile := t.TempDir()
	writeCatalogResource(t, withProfile, "general", "alpha", domain.TypeSkill)
	writeProfile(t, filepath.Join(withProfile, "catalog", "profiles"), "broken", "Broken", "references a ghost", []string{"ghost"}, nil)
	if _, err := runCLIAt(t, withProfile, "validate"); err == nil || !strings.Contains(err.Error(), `references unknown resource "ghost"`) {
		t.Fatalf("validate should reject a profile referencing an unknown resource: %v", err)
	}
}

func TestInvalidProjectConfig(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agents", "config.yaml"), []byte("version: [unterminated\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runCLIAt(t, dir, "doctor")
	if err == nil {
		t.Fatal("doctor with invalid config should fail")
	}
}

func TestCatalogLoadError(t *testing.T) {
	dir := t.TempDir()
	badDir := filepath.Join(dir, "catalog", "general", "skills", "broken")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, "manifest.yaml"), []byte("id: [unclosed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runCLIAt(t, dir, "browse")
	if err == nil || !strings.Contains(err.Error(), "load resource") {
		t.Fatalf("browse with broken catalog: %v", err)
	}
}

func TestListFiltersAndJSON(t *testing.T) {
	dir := t.TempDir()
	writeCatalogResource(t, dir, "go", "skill-a", domain.TypeSkill)
	writeCatalogResource(t, dir, "go", "agent-a", domain.TypeAgent)
	if _, err := runCLIAt(t, dir, "init", "--resource", "skill-a", "--resource", "agent-a", "--yes", "--no-detect"); err != nil {
		t.Fatal(err)
	}
	out, err := runCLIAt(t, dir, "list", "--type", "skill")
	if err != nil || !strings.Contains(out, "skill-a") || strings.Contains(out, "agent-a") {
		t.Fatalf("list type: %v\n%s", err, out)
	}
	out, err = runCLIAt(t, dir, "list", "--category", "go", "--json")
	if err != nil || !strings.Contains(out, `"id": "agent-a"`) {
		t.Fatalf("list json: %v\n%s", err, out)
	}

	// list works from the project even when the catalog is not at <dir>/catalog
	noCatalog := t.TempDir()
	if err := os.MkdirAll(filepath.Join(noCatalog, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".agents", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(noCatalog, ".agents", "manifest.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err = runCLIAt(t, noCatalog, "list")
	if err != nil {
		t.Fatalf("list without catalog: %v\n%s", err, out)
	}
	if !strings.Contains(out, "skill-a") || !strings.Contains(out, "agent-a") {
		t.Fatalf("list without catalog should show installed resources:\n%s", out)
	}
	if strings.Contains(out, "No resources installed") {
		t.Fatalf("list without catalog reported empty:\n%s", out)
	}
}

func TestCatalogEmptyMessage(t *testing.T) {
	if got := catalogEmptyMessage("", domain.ListFilter{}); got != "Catalog is empty." {
		t.Fatalf("empty catalog message = %q", got)
	}
	for _, filter := range []domain.ListFilter{{Category: "x"}, {Type: domain.TypeSkill}, {Tag: "x"}} {
		if got := catalogEmptyMessage("", filter); got != "No resources match." {
			t.Fatalf("filtered message for %+v = %q", filter, got)
		}
	}
	if got := catalogEmptyMessage("query", domain.ListFilter{}); got != "No resources match." {
		t.Fatalf("search message = %q", got)
	}
}

func TestCatalogWriterMayCreateCatalog(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "x.md")
	if err := os.WriteFile(src, []byte("---\nname: newcat-skill\n---\n# x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	newCat := filepath.Join(dir, "newcat")
	if out, err := runCLIAt(t, dir, "import", src, "--catalog", newCat); err != nil {
		t.Fatalf("import into new catalog: %q, %v", out, err)
	}
	if _, err := os.Stat(filepath.Join(newCat, "general", "skills", "newcat-skill", "manifest.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestInitWarnsOnUnmatchedExclude(t *testing.T) {
	t.Run("unmatched", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--exclude", "not-selected", "--exclude", "not-selected", "--harness", "stub", "--yes", "--no-detect")
		if err != nil || strings.Count(out, "Warning: excluded resource not-selected") != 1 {
			t.Fatalf("exclude warning: %q, %v", out, err)
		}
	})
	t.Run("matched", func(t *testing.T) {
		dir := t.TempDir()
		writeCatalogResource(t, dir, "general", "alpha", domain.TypeSkill)
		writeCatalogResource(t, dir, "general", "beta", domain.TypeSkill)
		out, err := runCLIAt(t, dir, "init", "--resource", "alpha", "--resource", "beta", "--exclude", "alpha", "--harness", "stub", "--yes", "--no-detect")
		if err != nil || strings.Contains(out, "Warning: excluded") || !strings.Contains(out, "Excluded: alpha") {
			t.Fatalf("matched exclude: %q, %v", out, err)
		}
	})
}

func TestCompletionUnknownShellFails(t *testing.T) {
	dir := t.TempDir()
	if _, err := runCLI(t, dir, "completion", "tcsh"); err == nil || !strings.Contains(err.Error(), "unknown shell") {
		t.Fatalf("completion tcsh err = %v", err)
	}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		if out, err := runCLI(t, dir, "completion", shell); err != nil || len(out) == 0 {
			t.Fatalf("completion %s: len=%d, %v", shell, len(out), err)
		}
	}
	if out, err := runCLI(t, dir, "completion"); err != nil || !strings.Contains(out, "Usage") {
		t.Fatalf("bare completion: %q, %v", out, err)
	}
	if _, err := runCLI(t, dir, "completion", "help"); err != nil {
		t.Fatalf("completion help: %v", err)
	}
}
