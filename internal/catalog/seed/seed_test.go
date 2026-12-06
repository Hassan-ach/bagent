package seed

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bagi/bagent/internal/domain"
	"gopkg.in/yaml.v3"
)

func fixtureOptions(t *testing.T) SeedOptions {
	t.Helper()
	base := t.TempDir()
	return SeedOptions{
		OpenCodeDir: filepath.Join(base, "opencode"),
		AgentsDir:   filepath.Join(base, "agents"),
		PiDir:       filepath.Join(base, "pi"),
		ECCRoot:     filepath.Join(base, "ecc"),
		OutputDir:   filepath.Join(base, "catalog"),
	}
}

var noFrontmatterIDs = map[string]bool{
	"go-reviewer":       true,
	"go-build-resolver": true,
	"rust-reviewer":     true,
	"java-reviewer":     true,
	"tdd-guide":         true,
	"planner":           true,
	"code-review-rule":  true,
}

// writeAllSources creates a tiny authored file for every curated spec so tests
// never depend on the real configuration trees.
func writeAllSources(t *testing.T, opts SeedOptions) {
	t.Helper()
	roots := map[string]string{
		rootOpenCode: opts.OpenCodeDir,
		rootAgents:   opts.AgentsDir,
		rootPi:       opts.PiDir,
		rootECC:      opts.ECCRoot,
	}
	for _, spec := range Curated() {
		path := filepath.Join(roots[spec.Source.Root], filepath.FromSlash(spec.Source.Path))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", spec.ID, err)
		}
		var content string
		if noFrontmatterIDs[spec.ID] {
			content = "# " + spec.ID + "\n\nAuthored body for " + spec.ID + ".\n"
		} else {
			content = "---\nname: " + spec.ID + "\n" +
				"description: 'Fixture description for " + spec.ID + ".'\n" +
				"metadata:\n  origin: ECC\n---\n\n" +
				"# " + spec.ID + "\n\nAuthored body for " + spec.ID + ".\n"
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write source for %s: %v", spec.ID, err)
		}
	}
}

func readManifest(t *testing.T, outputDir string, spec Spec) domain.Manifest {
	t.Helper()
	path := filepath.Join(outputDir, filepath.FromSlash(spec.Category),
		spec.Type.Plural(), spec.ID, "manifest.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read manifest for %s: %v", spec.ID, err)
	}
	var m domain.Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal manifest for %s: %v\n%s", spec.ID, err, data)
	}
	return m
}

func TestCuratedCoverage(t *testing.T) {
	specs := Curated()
	if len(specs) < 18 || len(specs) > 24 {
		t.Fatalf("curated set has %d resources, want 18-24", len(specs))
	}
	byID := map[string][]Spec{}
	byCategory := map[string]bool{}
	for _, spec := range specs {
		byID[spec.ID] = append(byID[spec.ID], spec)
		byCategory[spec.Category] = true
		if spec.Source.Root != rootOpenCode && spec.Source.Root != rootAgents &&
			spec.Source.Root != rootPi && spec.Source.Root != rootECC {
			t.Errorf("%s: unknown source root %q", spec.ID, spec.Source.Root)
		}
		if strings.TrimSpace(spec.Source.Path) == "" || isExcluded(spec.Source.Path) {
			t.Errorf("%s: invalid or excluded source path %q", spec.ID, spec.Source.Path)
		}
	}
	for id, group := range byID {
		if len(group) != 1 {
			t.Errorf("duplicate curated id %q (%d specs)", id, len(group))
		}
	}
	for _, id := range []string{
		"golang-patterns", "golang-testing", "tdd-workflow", "go-reviewer",
		"go-build-resolver", "planner", "tdd-guide", "plan", "git-workflow",
		"specification", "humanize-writing", "find-skills", "caveman",
		"code-review", "code-review-rule",
	} {
		if len(byID[id]) == 0 {
			t.Errorf("missing required curated id %q", id)
		}
	}
	var agentReview, ruleReview bool
	for _, spec := range specs {
		if spec.Category == "code-review" && spec.Type == domain.TypeAgent {
			agentReview = true
		}
		if spec.Category == "code-review" && spec.Type == domain.TypeRule {
			ruleReview = true
		}
	}
	if !agentReview || !ruleReview {
		t.Errorf("code-review needs an agent and a rule (agent=%v rule=%v)", agentReview, ruleReview)
	}
	for _, category := range []string{
		"languages/go", "languages/rust", "languages/java", "engineering",
		"testing", "code-review", "planning", "general/git", "general/documentation",
	} {
		if !byCategory[category] {
			t.Errorf("missing MVP category %q", category)
		}
	}
	for _, spec := range specs {
		for _, dep := range spec.Dependencies {
			if len(byID[dep]) == 0 {
				t.Errorf("%s: dependency %q is not in curated set", spec.ID, dep)
			}
		}
	}
}

func TestSplitFrontmatter(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantName    string
		wantDesc    string
		wantBody    string
		wantPresent bool
	}{
		{
			name:        "quoted description",
			input:       "---\nname: demo\ndescription: \"A demo skill.\"\n---\n\n# Demo\n\nbody\n",
			wantName:    "demo",
			wantDesc:    "A demo skill.",
			wantBody:    "# Demo\n\nbody\n",
			wantPresent: true,
		},
		{
			name:     "folded description with metadata",
			input:    "---\nname: folded\ndescription: >\n  First line\n  second line\nmetadata:\n  origin: ECC\n---\n\nbody only\n",
			wantName: "folded", wantDesc: "First line second line",
			wantBody: "body only\n", wantPresent: true,
		},
		{
			name:     "no frontmatter",
			input:    "# Legacy\n\nauthored as-is\n",
			wantBody: "# Legacy\n\nauthored as-is\n",
		},
		{
			name:        "paths-only rule frontmatter",
			input:       "---\npaths:\n  - \"**/*.go\"\n---\n# Rule\n\ntext\n",
			wantBody:    "# Rule\n\ntext\n",
			wantPresent: true,
		},
		{
			name:     "unterminated block stays body",
			input:    "---\nname: broken\n\ntext\n",
			wantBody: "---\nname: broken\n\ntext\n",
		},
		{
			name:     "invalid YAML description with a colon is recovered",
			input:    "---\nname: specification\ndescription: Transform ideas into specs. Read-only mode: no code.\n---\n\n# Spec\n",
			wantName: "specification", wantDesc: "Transform ideas into specs. Read-only mode: no code.",
			wantBody: "# Spec\n", wantPresent: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fm, body := splitFrontmatter([]byte(tc.input))
			if body != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
			if tc.wantPresent && fm == nil {
				t.Fatal("frontmatter map is nil")
			}
			if got := fieldString(fm, "name"); got != tc.wantName {
				t.Errorf("name = %q, want %q", got, tc.wantName)
			}
			if got := fieldString(fm, "description"); got != tc.wantDesc {
				t.Errorf("description = %q, want %q", got, tc.wantDesc)
			}
		})
	}
}

func TestIsExcluded(t *testing.T) {
	for _, path := range []string{
		"skills/node_modules/pkg/SKILL.md", "dist/bundle/SKILL.md",
		"sessions/latest/SKILL.md", ".git/config", "hooks/hooks.json",
		"agents/auth.json", "agents/settings.json", "agents/service.json",
		"agents/cli.json", "ecc-install-state.json", "skills/go.sum.lock",
		"../outside/SKILL.md",
	} {
		if !isExcluded(path) {
			t.Errorf("%q should be excluded", path)
		}
	}
	for _, path := range []string{
		"skills/golang-patterns/SKILL.md", "prompts/agents/planner.txt",
		"rules/common/code-review.md", "agents/code-architect.md",
	} {
		if isExcluded(path) {
			t.Errorf("%q should be allowed", path)
		}
	}
}

func TestRunWritesLayoutAndValidManifests(t *testing.T) {
	opts := fixtureOptions(t)
	writeAllSources(t, opts)
	// A stray file in an excluded source directory must never be imported.
	stray := filepath.Join(opts.OpenCodeDir, "node_modules", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(stray), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stray, []byte("# stray\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	written, err := Run(opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(written) != len(Curated()) {
		t.Fatalf("written %d resources, want %d: %v", len(written), len(Curated()), written)
	}
	if !sort.StringsAreSorted(written) {
		t.Errorf("written IDs not sorted: %v", written)
	}

	var manifests, bodies, sources int
	err = filepath.Walk(opts.OutputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			rel, _ := filepath.Rel(opts.OutputDir, path)
			if strings.Contains(rel, "node_modules") {
				t.Errorf("excluded directory copied into catalog: %s", rel)
			}
			return nil
		}
		switch info.Name() {
		case "manifest.yaml":
			manifests++
		case "source.yaml":
			sources++
		case "SKILL.md":
			bodies++
		default:
			if strings.HasSuffix(info.Name(), ".md") {
				bodies++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk catalog: %v", err)
	}
	if manifests != len(Curated()) || bodies != len(Curated()) || sources != len(Curated()) {
		t.Errorf("counts: manifests=%d bodies=%d sources=%d, want %d each",
			manifests, bodies, sources, len(Curated()))
	}

	for _, spec := range Curated() {
		m := readManifest(t, opts.OutputDir, spec)
		if m.ID != spec.ID || m.Version != seedVersion || m.Type != spec.Type || m.Category != spec.Category {
			t.Errorf("%s: unexpected manifest identity: %+v", spec.ID, m)
		}
		if m.Name == "" || m.Description == "" || m.Version == "" ||
			m.ID == "" || string(m.Type) == "" || m.Category == "" {
			t.Errorf("%s: empty manifest invariant: %+v", spec.ID, m)
		}
		if !m.Type.Valid() {
			t.Errorf("%s: invalid type %q", spec.ID, m.Type)
		}
		if !strings.Contains(m.Description, "(source: ") {
			t.Errorf("%s: missing provenance suffix: %q", spec.ID, m.Description)
		}
		bodyName := bodyFileName(spec.Type, spec.ID)
		found := false
		for _, f := range m.Files {
			if f == bodyName {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: files %v does not contain %q", spec.ID, m.Files, bodyName)
		}
		if len(m.Compatibility.Harnesses) == 0 {
			t.Errorf("%s: no harness capabilities", spec.ID)
		}
		for _, h := range m.Compatibility.Harnesses {
			if h.Name == "" || !h.Strategy.Valid() {
				t.Errorf("%s: invalid harness %+v", spec.ID, h)
			}
		}
		for _, dep := range m.Dependencies {
			if dep.Constraint != ">="+seedVersion {
				t.Errorf("%s: dependency %s constraint %q", spec.ID, dep.ID, dep.Constraint)
			}
		}
		dir := filepath.Join(opts.OutputDir, filepath.FromSlash(spec.Category), spec.Type.Plural(), spec.ID)
		sourceData, err := os.ReadFile(filepath.Join(dir, "source.yaml"))
		if err != nil {
			t.Fatalf("read source.yaml for %s: %v", spec.ID, err)
		}
		var src sourceFile
		if err := yaml.Unmarshal(sourceData, &src); err != nil {
			t.Fatalf("unmarshal source.yaml for %s: %v", spec.ID, err)
		}
		if src.Catalog != spec.Source.Root || src.Path != filepath.ToSlash(filepath.Clean(spec.Source.Path)) {
			t.Errorf("%s: unexpected provenance %+v", spec.ID, src)
		}
	}
}

func TestFrontmatterStrippedFromBodies(t *testing.T) {
	opts := fixtureOptions(t)
	writeAllSources(t, opts)
	if _, err := Run(opts); err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, spec := range Curated() {
		dir := filepath.Join(opts.OutputDir, filepath.FromSlash(spec.Category),
			spec.Type.Plural(), spec.ID)
		body, err := os.ReadFile(filepath.Join(dir, bodyFileName(spec.Type, spec.ID)))
		if err != nil {
			t.Fatalf("read body for %s: %v", spec.ID, err)
		}
		text := string(body)
		if strings.HasPrefix(text, "---") || strings.Contains(text, "description: 'Fixture description") {
			t.Errorf("%s: frontmatter leaked into body: %q", spec.ID, text[:min(len(text), 80)])
		}
		if !strings.Contains(text, "Authored body for "+spec.ID+".") {
			t.Errorf("%s: authored body was lost", spec.ID)
		}
	}
}

func TestIdempotentAndUnrelatedFilesUntouched(t *testing.T) {
	opts := fixtureOptions(t)
	writeAllSources(t, opts)

	// Occupy one generated manifest with an unrelated, user-owned file.
	occupied := filepath.Join(opts.OutputDir, "languages", "go", "skills", "golang-patterns", "manifest.yaml")
	if err := os.MkdirAll(filepath.Dir(occupied), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(occupied, []byte("user content\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rootNote := filepath.Join(opts.OutputDir, "unrelated.txt")
	if err := os.WriteFile(rootNote, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	first, err := Run(opts)
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	for _, id := range first {
		if id == "golang-patterns" {
			t.Error("occupied resource should not be reported as written")
		}
	}
	data, err := os.ReadFile(occupied)
	if err != nil || string(data) != "user content\n" {
		t.Errorf("unrelated manifest was modified: %q, %v", data, err)
	}

	managed := filepath.Join(opts.OutputDir, "languages", "go", "skills", "golang-testing", "manifest.yaml")
	before, err := os.ReadFile(managed)
	if err != nil {
		t.Fatalf("read managed manifest: %v", err)
	}
	// Remove one managed body: a later Run must restore it.
	bodyPath := filepath.Join(opts.OutputDir, "languages", "go", "skills", "golang-testing", "SKILL.md")
	if err := os.Remove(bodyPath); err != nil {
		t.Fatalf("remove managed body: %v", err)
	}

	second, err := Run(opts)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if len(first) != len(second) {
		t.Fatalf("written IDs changed: %v -> %v", first, second)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("written IDs changed: %v -> %v", first, second)
		}
	}
	after, err := os.ReadFile(managed)
	if err != nil || string(after) != string(before) {
		t.Errorf("managed manifest changed between runs")
	}
	if _, err := os.Stat(bodyPath); err != nil {
		t.Errorf("deleted managed body was not restored: %v", err)
	}
	data, err = os.ReadFile(rootNote)
	if err != nil || string(data) != "keep me\n" {
		t.Errorf("unrelated root file was modified: %q, %v", data, err)
	}

	trackedData, err := os.ReadFile(filepath.Join(opts.OutputDir, trackedFileName))
	if err != nil {
		t.Fatalf("read tracking file: %v", err)
	}
	var state trackedState
	if err := json.Unmarshal(trackedData, &state); err != nil {
		t.Fatalf("unmarshal tracking file: %v", err)
	}
	for _, f := range state.Files {
		if strings.Contains(f, "unrelated.txt") || strings.Contains(f, "golang-patterns/manifest.yaml") {
			t.Errorf("unrelated file was tracked: %q", f)
		}
	}
}

func TestMissingSourcesAreSkipped(t *testing.T) {
	opts := fixtureOptions(t)
	writeAllSources(t, opts)
	missing := filepath.Join(opts.OpenCodeDir, "skills", "golang-testing", "SKILL.md")
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	written, err := Run(opts)
	if err != nil {
		t.Fatalf("Run with a missing source: %v", err)
	}
	for _, id := range written {
		if id == "golang-testing" {
			t.Error("resource with missing source should be skipped")
		}
	}
	if len(written) != len(Curated())-1 {
		t.Errorf("written %d, want %d", len(written), len(Curated())-1)
	}
}

func TestRunRequiresOutputDir(t *testing.T) {
	if _, err := Run(SeedOptions{}); err == nil {
		t.Error("Run with empty OutputDir should fail")
	}
}
