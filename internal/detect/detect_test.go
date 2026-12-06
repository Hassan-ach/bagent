package detect

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fixture creates a temporary directory populated with the named files.
func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatalf("write fixture %q: %v", name, err)
		}
	}
	return dir
}

func TestDetectMarkers(t *testing.T) {
	tests := []struct {
		name          string
		files         map[string]string
		wantLanguage  string
		wantFramework string
		wantEvidence  string
		wantID        string
	}{
		{
			name:         "cargo",
			files:        map[string]string{"Cargo.toml": "[package]\nname = \"demo\"\n"},
			wantLanguage: "rust",
			wantEvidence: "Cargo.toml",
			wantID:       "rust-patterns",
		},
		{
			name:         "go module",
			files:        map[string]string{"go.mod": "module example.com/demo\n"},
			wantLanguage: "go",
			wantEvidence: "go.mod",
			wantID:       "golang-patterns",
		},
		{
			name:         "maven",
			files:        map[string]string{"pom.xml": "<project/>"},
			wantLanguage: "java",
			wantEvidence: "pom.xml",
			wantID:       "java-patterns",
		},
		{
			name:         "gradle",
			files:        map[string]string{"build.gradle": "plugins {}\n"},
			wantLanguage: "java",
			wantEvidence: "build.gradle",
			wantID:       "java-patterns",
		},
		{
			name:         "package json",
			files:        map[string]string{"package.json": `{"name":"demo"}`},
			wantLanguage: "javascript",
			wantEvidence: "package.json",
			wantID:       "frontend-patterns",
		},
		{
			name:         "pyproject",
			files:        map[string]string{"pyproject.toml": "[project]\nname = \"demo\"\n"},
			wantLanguage: "python",
			wantEvidence: "pyproject.toml",
			wantID:       "python-patterns",
		},
		{
			name:         "dockerfile",
			files:        map[string]string{"Dockerfile": "FROM scratch\n"},
			wantLanguage: "docker",
			wantEvidence: "Dockerfile",
			wantID:       "docker-patterns",
		},
		{
			name:         "docker compose yml",
			files:        map[string]string{"docker-compose.yml": "services: {}\n"},
			wantLanguage: "docker-compose",
			wantEvidence: "docker-compose.yml",
			wantID:       "docker-patterns",
		},
		{
			name:         "compose yaml",
			files:        map[string]string{"compose.yaml": "services: {}\n"},
			wantLanguage: "docker-compose",
			wantEvidence: "compose.yaml",
			wantID:       "docker-patterns",
		},
		{
			name:         "terraform tf",
			files:        map[string]string{"main.tf": "resource \"null_resource\" \"a\" {}\n"},
			wantLanguage: "terraform",
			wantEvidence: "main.tf",
			wantID:       "terraform-patterns",
		},
		{
			name:         "terraform tf json",
			files:        map[string]string{"main.tf.json": `{"resource":{}}`},
			wantLanguage: "terraform",
			wantEvidence: "main.tf.json",
			wantID:       "terraform-patterns",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recs, err := Detect(fixture(t, tt.files))
			if err != nil {
				t.Fatalf("Detect() error = %v", err)
			}
			if len(recs) != 1 {
				t.Fatalf("Detect() returned %d recommendations, want 1: %+v", len(recs), recs)
			}
			r := recs[0]
			if r.Language != tt.wantLanguage {
				t.Errorf("Language = %q, want %q", r.Language, tt.wantLanguage)
			}
			if r.Framework != tt.wantFramework {
				t.Errorf("Framework = %q, want %q", r.Framework, tt.wantFramework)
			}
			if r.Evidence != tt.wantEvidence {
				t.Errorf("Evidence = %q, want %q", r.Evidence, tt.wantEvidence)
			}
			if !contains(r.ResourceIDs, tt.wantID) {
				t.Errorf("ResourceIDs = %v, want to contain %q", r.ResourceIDs, tt.wantID)
			}
			if r.Confidence <= 0 || r.Confidence > 1 {
				t.Errorf("Confidence = %v, want within (0, 1]", r.Confidence)
			}
		})
	}
}

func TestDetectPackageJSONHints(t *testing.T) {
	tests := []struct {
		name           string
		content        string
		wantLanguage   string
		wantFramework  string
		wantConfidence float64
	}{
		{
			name:           "typescript dependency",
			content:        `{"dependencies":{"typescript":"^5.4.0"}}`,
			wantLanguage:   "typescript",
			wantConfidence: 0.9,
		},
		{
			name:           "react dependency",
			content:        `{"dependencies":{"react":"^18.0.0"}}`,
			wantLanguage:   "javascript",
			wantFramework:  "react",
			wantConfidence: 0.9,
		},
		{
			name:           "next in dev dependencies",
			content:        `{"devDependencies":{"next":"14.0.0"}}`,
			wantLanguage:   "javascript",
			wantFramework:  "next.js",
			wantConfidence: 0.9,
		},
		{
			name:           "express dependency",
			content:        `{"dependencies":{"express":"^4.0.0"}}`,
			wantLanguage:   "javascript",
			wantFramework:  "express",
			wantConfidence: 0.9,
		},
		{
			name:           "vue dependency",
			content:        `{"dependencies":{"vue":"^3.0.0"}}`,
			wantLanguage:   "javascript",
			wantFramework:  "vue",
			wantConfidence: 0.9,
		},
		{
			name:           "typescript and framework",
			content:        `{"dependencies":{"typescript":"5.0.0","next":"14.0.0"}}`,
			wantLanguage:   "typescript",
			wantFramework:  "next.js",
			wantConfidence: 0.95,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recs, err := Detect(fixture(t, map[string]string{"package.json": tt.content}))
			if err != nil {
				t.Fatalf("Detect() error = %v", err)
			}
			if len(recs) != 1 {
				t.Fatalf("Detect() returned %d recommendations, want 1", len(recs))
			}
			r := recs[0]
			if r.Language != tt.wantLanguage {
				t.Errorf("Language = %q, want %q", r.Language, tt.wantLanguage)
			}
			if r.Framework != tt.wantFramework {
				t.Errorf("Framework = %q, want %q", r.Framework, tt.wantFramework)
			}
			if r.Confidence != tt.wantConfidence {
				t.Errorf("Confidence = %v, want %v", r.Confidence, tt.wantConfidence)
			}
		})
	}
}

func TestDetectMalformedPackageJSON(t *testing.T) {
	recs, err := Detect(fixture(t, map[string]string{"package.json": `{ "dependencies": `}))
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if len(recs) != 1 {
		t.Fatalf("Detect() returned %d recommendations, want 1", len(recs))
	}
	if recs[0].Language != "javascript" || recs[0].Framework != "" {
		t.Errorf("malformed package.json = %+v, want javascript with no framework", recs[0])
	}
	if recs[0].Confidence != 0.5 {
		t.Errorf("Confidence = %v, want 0.5 for malformed package.json", recs[0].Confidence)
	}
}

func TestDetectMultipleMarkersDeterministicOrder(t *testing.T) {
	files := map[string]string{
		"Cargo.toml":   "[package]\n",
		"build.gradle": "plugins {}\n",
		"go.mod":       "module example.com/demo\n",
		"package.json": `{"name":"demo"}`,
		"pom.xml":      "<project/>",
	}
	dir := fixture(t, files)

	first, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	for i := 0; i < 5; i++ {
		again, err := Detect(dir)
		if err != nil {
			t.Fatalf("Detect() error = %v", err)
		}
		if !reflect.DeepEqual(first, again) {
			t.Fatalf("Detect() is not deterministic: %+v vs %+v", first, again)
		}
	}

	gotLang := make([]string, 0, len(first))
	for _, r := range first {
		gotLang = append(gotLang, r.Language)
	}
	wantLang := []string{"go", "java", "javascript", "rust"}
	if !reflect.DeepEqual(gotLang, wantLang) {
		t.Errorf("languages = %v, want %v", gotLang, wantLang)
	}
	// Two markers for the same language must be merged and their evidence sorted.
	if len(first) != 4 {
		t.Fatalf("got %d recommendations, want 4", len(first))
	}
	for _, r := range first {
		if r.Language == "java" && r.Evidence != "build.gradle, pom.xml" {
			t.Errorf("java evidence = %q, want %q", r.Evidence, "build.gradle, pom.xml")
		}
	}
}

func TestDetectNoMarkers(t *testing.T) {
	recs, err := Detect(t.TempDir())
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if len(recs) != 0 {
		t.Errorf("Detect() = %+v, want no recommendations", recs)
	}
}

func TestDetectMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "does-not-exist")
	if _, err := Detect(dir); err == nil {
		t.Fatal("Detect() error = nil, want an error for a missing directory")
	} else if !strings.Contains(err.Error(), dir) {
		t.Errorf("error %q does not include the directory path", err)
	}
}

func TestDetectFileAsDir(t *testing.T) {
	dir := fixture(t, map[string]string{"blocker": "not a directory"})
	if _, err := Detect(filepath.Join(dir, "blocker")); err == nil {
		t.Fatal("Detect() error = nil, want an error when dir is a file")
	}
}

func TestDetectSkipsPermissionErrors(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses filesystem permission bits")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[package]\n"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatalf("chmod fixture: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	recs, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v, want permission errors skipped", err)
	}
	if len(recs) != 0 {
		t.Errorf("Detect() = %+v, want no recommendations for unreadable directory", recs)
	}
}

func TestDetectIsReadOnly(t *testing.T) {
	files := map[string]string{
		"Cargo.toml":   "[package]\n",
		"go.mod":       "module example.com/demo\n",
		"package.json": `{"name":"demo"}`,
	}
	dir := fixture(t, files)

	before := snapshot(t, dir)
	if _, err := Detect(dir); err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	after := snapshot(t, dir)
	if !reflect.DeepEqual(before, after) {
		t.Errorf("Detect() changed the project directory: before=%v after=%v", before, after)
	}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%q): %v", dir, err)
	}
	out := make(map[string]string, len(entries))
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("ReadFile(%q): %v", e.Name(), err)
		}
		out[e.Name()] = string(data)
	}
	return out
}

func TestSummarizeEmpty(t *testing.T) {
	if got := Summarize(nil); got != "No recommendations." {
		t.Errorf("Summarize(nil) = %q, want %q", got, "No recommendations.")
	}
}

func TestSummarize(t *testing.T) {
	recs := []Recommendation{
		{
			Language:    "go",
			Framework:   "",
			ResourceIDs: []string{"golang-patterns", "tdd-workflow"},
			Evidence:    "go.mod",
			Confidence:  0.9,
		},
		{
			Language:    "javascript",
			Framework:   "react",
			ResourceIDs: []string{"frontend-patterns"},
			Evidence:    "package.json",
			Confidence:  0.9,
		},
	}
	got := Summarize(recs)
	for _, want := range []string{"go", "go.mod", "golang-patterns", "javascript", "react", "frontend-patterns"} {
		if !strings.Contains(got, want) {
			t.Errorf("Summarize() = %q, want it to contain %q", got, want)
		}
	}
	if strings.Count(got, "\n") != 2 {
		t.Errorf("Summarize() = %q, want one line per recommendation plus a header", got)
	}
}

func TestDetectReturnedSlicesAreIndependent(t *testing.T) {
	dir := fixture(t, map[string]string{"go.mod": "module example.com/demo\n"})
	first, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	first[0].ResourceIDs[0] = "mutated"
	again, err := Detect(dir)
	if err != nil {
		t.Fatalf("Detect() error = %v", err)
	}
	if again[0].ResourceIDs[0] == "mutated" {
		t.Error("Detect() returned slices that share backing storage between calls")
	}
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
