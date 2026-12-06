// Package detect inspects a project directory and recommends canonical
// resources. It is strictly read-only: recommendations are suggestions for the
// user to approve, never an installation.
package detect

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Recommendation is a single detection result. ResourceIDs are suggestions
// from the canonical catalog; nothing is installed without user approval.
type Recommendation struct {
	Language    string
	Framework   string
	ResourceIDs []string
	Evidence    string
	Confidence  float64
}

var (
	rustResources       = []string{"rust-patterns", "rust-testing", "tdd-workflow", "code-review", "git-workflow"}
	goResources         = []string{"golang-patterns", "golang-testing", "tdd-workflow", "code-review", "git-workflow"}
	javaResources       = []string{"java-patterns", "springboot-patterns", "tdd-workflow", "code-review", "git-workflow"}
	pythonResources     = []string{"python-patterns", "python-testing", "tdd-workflow", "code-review", "git-workflow"}
	dockerResources     = []string{"docker-patterns", "deployment-patterns", "security-review", "git-workflow"}
	composeResources    = []string{"docker-patterns", "deployment-patterns", "git-workflow"}
	terraformResources  = []string{"terraform-patterns", "security-review", "git-workflow"}
	javascriptResources = []string{"frontend-patterns", "tdd-workflow", "code-review", "git-workflow"}
	typescriptResources = []string{"typescript-patterns", "frontend-patterns", "tdd-workflow", "code-review", "git-workflow"}
)

// frameworkHints is checked in this order so a result is deterministic even
// when a package declares several frameworks.
var frameworkHints = []struct {
	dependency string
	framework  string
}{
	{"next", "next.js"},
	{"react", "react"},
	{"vue", "vue"},
	{"express", "express"},
}

const (
	confidenceStrong    = 0.9
	confidenceDouble    = 0.95
	confidenceWeak      = 0.8
	confidenceMalformed = 0.5
)

// Detect inspects dir for known project markers and returns recommendations in
// a deterministic order (language, then evidence). Missing markers and
// permission errors are skipped; other errors are returned with context.
func Detect(dir string) ([]Recommendation, error) {
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return nil, nil
		}
		return nil, fmt.Errorf("detect project %q: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("detect project %q: not a directory", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrPermission) {
			return nil, nil
		}
		return nil, fmt.Errorf("detect project %q: read directory: %w", dir, err)
	}

	files := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			files[entry.Name()] = true
		}
	}

	recs := make([]Recommendation, 0, 8)
	add := func(language, framework, evidence string, ids []string, confidence float64) {
		recs = append(recs, Recommendation{
			Language:    language,
			Framework:   framework,
			ResourceIDs: copyIDs(ids),
			Evidence:    evidence,
			Confidence:  confidence,
		})
	}

	if files["Cargo.toml"] {
		add("rust", "", "Cargo.toml", rustResources, confidenceStrong)
	}
	if files["go.mod"] {
		add("go", "", "go.mod", goResources, confidenceStrong)
	}

	javaEvidence := markers(files, "pom.xml", "build.gradle")
	if len(javaEvidence) > 0 {
		confidence := confidenceStrong
		if len(javaEvidence) > 1 {
			confidence = confidenceDouble
		}
		add("java", "", strings.Join(javaEvidence, ", "), javaResources, confidence)
	}

	if files["pyproject.toml"] {
		add("python", "", "pyproject.toml", pythonResources, confidenceStrong)
	}
	if files["Dockerfile"] {
		add("docker", "", "Dockerfile", dockerResources, confidenceStrong)
	}

	composeEvidence := markers(files, "compose.yaml", "docker-compose.yml")
	if len(composeEvidence) > 0 {
		add("docker-compose", "", strings.Join(composeEvidence, ", "), composeResources, confidenceStrong)
	}

	terraformEvidence := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || (!strings.HasSuffix(name, ".tf") && !strings.HasSuffix(name, ".tf.json")) {
			continue
		}
		terraformEvidence = append(terraformEvidence, name)
	}
	if len(terraformEvidence) > 0 {
		sort.Strings(terraformEvidence)
		add("terraform", "", strings.Join(terraformEvidence, ", "), terraformResources, confidenceStrong)
	}

	if files["package.json"] {
		rec, ok, err := detectPackageJSON(dir)
		if err != nil {
			return nil, err
		}
		if ok {
			recs = append(recs, rec)
		}
	}

	sort.SliceStable(recs, func(i, j int) bool {
		if recs[i].Language != recs[j].Language {
			return recs[i].Language < recs[j].Language
		}
		return recs[i].Evidence < recs[j].Evidence
	})
	return recs, nil
}

// detectPackageJSON decides between JavaScript and TypeScript and looks for
// framework dependencies. A malformed manifest still yields a low-confidence
// recommendation instead of an error or a panic.
func detectPackageJSON(dir string) (Recommendation, bool, error) {
	path := filepath.Join(dir, "package.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
			return Recommendation{}, false, nil
		}
		return Recommendation{}, false, fmt.Errorf("detect project: read %q: %w", path, err)
	}

	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	malformed := json.Unmarshal(data, &pkg) != nil

	language := "javascript"
	ids := javascriptResources
	confidence := confidenceWeak
	framework := ""
	if malformed {
		confidence = confidenceMalformed
	} else {
		if _, ok := pkg.Dependencies["typescript"]; ok {
			language = "typescript"
			ids = typescriptResources
		}
		if _, ok := pkg.DevDependencies["typescript"]; ok {
			language = "typescript"
			ids = typescriptResources
		}
		for _, hint := range frameworkHints {
			_, inDeps := pkg.Dependencies[hint.dependency]
			_, inDevDeps := pkg.DevDependencies[hint.dependency]
			if inDeps || inDevDeps {
				framework = hint.framework
				break
			}
		}
		switch {
		case framework != "" && language == "typescript":
			confidence = confidenceDouble
		case framework != "" || language == "typescript":
			confidence = confidenceStrong
		}
	}

	return Recommendation{
		Language:    language,
		Framework:   framework,
		ResourceIDs: copyIDs(ids),
		Evidence:    "package.json",
		Confidence:  confidence,
	}, true, nil
}

// markers returns the present names in a stable order.
func markers(files map[string]bool, names ...string) []string {
	out := make([]string, 0, len(names))
	for _, name := range names {
		if files[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func copyIDs(ids []string) []string {
	return append([]string(nil), ids...)
}

// Summarize renders recommendations as a short, deterministic list.
func Summarize(recs []Recommendation) string {
	if len(recs) == 0 {
		return "No recommendations."
	}
	var b strings.Builder
	b.WriteString("Recommended resources:\n")
	for _, r := range recs {
		label := r.Language
		if r.Framework != "" {
			label += "/" + r.Framework
		}
		fmt.Fprintf(&b, "- %s (%s, confidence %s): %s\n",
			label,
			r.Evidence,
			strconv.FormatFloat(r.Confidence, 'f', 2, 64),
			strings.Join(r.ResourceIDs, ", "),
		)
	}
	return strings.TrimSuffix(b.String(), "\n")
}
