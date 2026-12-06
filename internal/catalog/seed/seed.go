// Package seed regenerates the curated starter catalog from the local ECC,
// OpenCode, Pi and cross-harness configuration trees.
//
// It is intentionally a one-way importer: bodies are copied verbatim after
// frontmatter is removed, and metadata is synthesized into domain.Manifest
// documents. Files not previously written by this package are never changed.
package seed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bagi/bagent/internal/domain"
	"gopkg.in/yaml.v3"
)

const seedVersion = "0.1.0"
const trackedFileName = ".seed-manifest.json"

// SeedOptions points Run at the source trees and the catalog output root.
// Empty source paths default to the standard locations in the user's home
// directory; OutputDir is required.
type SeedOptions struct {
	OpenCodeDir string
	AgentsDir   string
	PiDir       string
	ECCRoot     string
	OutputDir   string
}

const (
	rootOpenCode = "opencode"
	rootAgents   = "agents"
	rootPi       = "pi"
	rootECC      = "ecc"
)

// SourceRef identifies one authored file in a source tree.
type SourceRef struct {
	Root string // one of rootOpenCode, rootAgents, rootPi, rootECC
	Path string // slash-separated path relative to the source root
}

// Spec describes one curated resource: where it comes from and how it is
// placed in the catalog. Name and Description override values that cannot be
// recovered from a source file (for example legacy prompts without
// frontmatter).
type Spec struct {
	ID           string
	Name         string
	Category     string
	Type         domain.ResourceType
	Description  string
	Tags         []string
	Dependencies []string
	Requirements domain.Requirements
	Source       SourceRef
}

// Curated returns a fresh copy of the curated seed set. Callers may mutate the
// result without affecting subsequent calls.
func Curated() []Spec {
	return []Spec{
		{
			ID: "golang-patterns", Category: "languages/go", Type: domain.TypeSkill,
			Tags:   []string{"go", "patterns", "idiomatic"},
			Source: SourceRef{rootOpenCode, "skills/golang-patterns/SKILL.md"},
		},
		{
			ID: "golang-testing", Category: "languages/go", Type: domain.TypeSkill,
			Tags:         []string{"go", "testing", "table-driven"},
			Dependencies: []string{"golang-patterns"},
			Source:       SourceRef{rootOpenCode, "skills/golang-testing/SKILL.md"},
		},
		{
			ID: "go-reviewer", Name: "Go Reviewer", Category: "languages/go", Type: domain.TypeAgent,
			Description:  "Senior Go code reviewer that checks idiomatic Go, correctness and security of Go changes.",
			Tags:         []string{"go", "review", "security"},
			Dependencies: []string{"golang-patterns"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/go-reviewer.txt"},
		},
		{
			ID: "go-build-resolver", Name: "Go Build Error Resolver", Category: "languages/go", Type: domain.TypeAgent,
			Description:  "Diagnoses and fixes Go build, vet and linter errors with minimal surgical changes.",
			Tags:         []string{"go", "build", "debugging"},
			Dependencies: []string{"golang-patterns"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/go-build-resolver.txt"},
		},
		{
			ID: "rust-patterns", Category: "languages/rust", Type: domain.TypeSkill,
			Tags:   []string{"rust", "patterns", "ownership"},
			Source: SourceRef{rootOpenCode, "skills/rust-patterns/SKILL.md"},
		},
		{
			ID: "rust-testing", Category: "languages/rust", Type: domain.TypeSkill,
			Tags:         []string{"rust", "testing", "tdd"},
			Dependencies: []string{"rust-patterns"},
			Source:       SourceRef{rootOpenCode, "skills/rust-testing/SKILL.md"},
		},
		{
			ID: "rust-reviewer", Name: "Rust Reviewer", Category: "languages/rust", Type: domain.TypeAgent,
			Description:  "Senior Rust code reviewer that checks safety, idiomatic patterns and performance.",
			Tags:         []string{"rust", "review", "safety"},
			Dependencies: []string{"rust-patterns"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/rust-reviewer.txt"},
		},
		{
			ID: "springboot-patterns", Category: "languages/java", Type: domain.TypeSkill,
			Tags:   []string{"java", "spring-boot", "backend"},
			Source: SourceRef{rootOpenCode, "skills/springboot-patterns/SKILL.md"},
		},
		{
			ID: "java-reviewer", Name: "Java Reviewer", Category: "languages/java", Type: domain.TypeAgent,
			Description:  "Senior Java engineer that reviews idiomatic Java, Spring Boot and Quarkus changes.",
			Tags:         []string{"java", "review", "spring-boot"},
			Dependencies: []string{"springboot-patterns"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/java-reviewer.txt"},
		},
		{
			ID: "hexagonal-architecture", Category: "engineering", Type: domain.TypeSkill,
			Tags:   []string{"architecture", "ports-and-adapters", "clean-code"},
			Source: SourceRef{rootOpenCode, "skills/hexagonal-architecture/SKILL.md"},
		},
		{
			ID: "code-architect", Name: "Code Architect", Category: "engineering", Type: domain.TypeAgent,
			Tags:         []string{"architecture", "design", "planning"},
			Dependencies: []string{"hexagonal-architecture"},
			Source:       SourceRef{rootOpenCode, "agents/code-architect.md"},
		},
		{
			ID: "tdd-workflow", Category: "testing", Type: domain.TypeSkill,
			Tags:   []string{"tdd", "testing", "coverage"},
			Source: SourceRef{rootOpenCode, "skills/tdd-workflow/SKILL.md"},
		},
		{
			ID: "tdd-guide", Name: "TDD Guide", Category: "testing", Type: domain.TypeAgent,
			Description:  "Enforces tests-before-code and guides the Red-Green-Refactor cycle with 80%+ coverage.",
			Tags:         []string{"tdd", "testing", "coverage"},
			Dependencies: []string{"tdd-workflow"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/tdd-guide.txt"},
		},
		{
			ID: "code-review", Name: "Code Review", Category: "code-review", Type: domain.TypeAgent,
			Tags:   []string{"review", "correctness", "security"},
			Source: SourceRef{rootPi, "agents/code-review.md"},
		},
		{
			ID: "code-review-rule", Name: "Code Review Standards", Category: "code-review", Type: domain.TypeRule,
			Description: "Standards defining when and how to conduct code reviews before merging changes.",
			Tags:        []string{"review", "standards", "quality"},
			Source:      SourceRef{rootECC, "rules/common/code-review.md"},
		},
		{
			ID: "plan", Name: "Plan Command", Category: "planning", Type: domain.TypeCommand,
			Tags:   []string{"planning", "command", "implementation"},
			Source: SourceRef{rootOpenCode, "commands/plan.md"},
		},
		{
			ID: "specification", Category: "planning", Type: domain.TypeSkill,
			Tags:   []string{"specification", "requirements", "planning"},
			Source: SourceRef{rootPi, "skills/specification/SKILL.md"},
		},
		{
			ID: "planner", Name: "Planner", Category: "planning", Type: domain.TypeAgent,
			Description:  "Creates comprehensive, actionable implementation plans with dependencies, risks and ordered steps.",
			Tags:         []string{"planning", "requirements", "implementation"},
			Dependencies: []string{"specification"},
			Source:       SourceRef{rootOpenCode, "prompts/agents/planner.txt"},
		},
		{
			ID: "git-workflow", Category: "general/git", Type: domain.TypeSkill,
			Tags:   []string{"git", "workflow", "commits"},
			Source: SourceRef{rootOpenCode, "skills/git-workflow/SKILL.md"},
		},
		{
			ID: "commit", Name: "Commit Message", Category: "general/git", Type: domain.TypeCommand,
			Tags:   []string{"git", "commit", "conventional-commits"},
			Source: SourceRef{rootPi, "prompts/commit.md"},
		},
		{
			ID: "documentation", Name: "Documentation", Category: "general/documentation", Type: domain.TypeAgent,
			Tags:   []string{"documentation", "accuracy", "maintenance"},
			Source: SourceRef{rootPi, "agents/documentation.md"},
		},
		{
			ID: "humanize-writing", Category: "general/documentation", Type: domain.TypeSkill,
			Tags:   []string{"writing", "documentation", "voice"},
			Source: SourceRef{rootAgents, "skills/humanize-writing/SKILL.md"},
		},
		{
			ID: "find-skills", Category: "engineering", Type: domain.TypeSkill,
			Tags:   []string{"discovery", "skills", "capabilities"},
			Source: SourceRef{rootAgents, "skills/find-skills/SKILL.md"},
		},
		{
			ID: "caveman", Category: "engineering", Type: domain.TypeSkill,
			Tags:   []string{"communication", "token-efficiency", "style"},
			Source: SourceRef{rootAgents, "skills/caveman/SKILL.md"},
		},
	}
}

// sourceFile is the companion provenance file written next to each manifest.
type sourceFile struct {
	Catalog  string `yaml:"catalog"`
	Path     string `yaml:"path"`
	URL      string `yaml:"url"`
	Revision string `yaml:"revision"`
}

type trackedState struct {
	Files []string `json:"files"`
}

var excludedSegments = map[string]bool{
	"node_modules": true,
	"dist":         true,
	"sessions":     true,
	".git":         true,
	"hooks":        true,
}

var excludedNames = map[string]bool{
	"auth.json":              true,
	"settings.json":          true,
	"service.json":           true,
	"cli.json":               true,
	"ecc-install-state.json": true,
}

// isExcluded reports whether a relative source path is one of the paths this
// importer must never read or copy.
func isExcluded(rel string) bool {
	normalized := filepath.ToSlash(rel)
	for _, part := range strings.Split(normalized, "/") {
		if part == "" || part == "." || part == ".." {
			if part == ".." {
				return true
			}
			continue
		}
		if excludedSegments[part] || excludedNames[part] || strings.HasSuffix(part, ".lock") {
			return true
		}
	}
	return false
}

// sourceRoots resolves the four source trees, applying home-directory defaults.
func sourceRoots(opts SeedOptions) (map[string]string, error) {
	home, err := os.UserHomeDir()
	if err != nil && (opts.OpenCodeDir == "" || opts.AgentsDir == "" || opts.PiDir == "" || opts.ECCRoot == "") {
		return nil, fmt.Errorf("seed: resolve home directory: %w", err)
	}
	withDefault := func(v, suffix string) string {
		if v != "" {
			return filepath.Clean(v)
		}
		return filepath.Join(home, suffix)
	}
	return map[string]string{
		rootOpenCode: withDefault(opts.OpenCodeDir, ".config/opencode"),
		rootAgents:   withDefault(opts.AgentsDir, ".agents"),
		rootPi:       withDefault(opts.PiDir, ".pi/agent"),
		rootECC:      withDefault(opts.ECCRoot, "Downloads/ECC"),
	}, nil
}

func sourceLabel(root string) string {
	switch root {
	case rootPi:
		return "Pi"
	case rootAgents:
		return "cross-harness skills"
	default:
		return "ECC"
	}
}

// fallbackFields recovers name and description from frontmatter that is not
// strictly valid YAML (a description containing "mode: value", for example).
func fallbackFields(lines []string) map[string]any {
	out := map[string]any{}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			continue
		}
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		if key != "name" && key != "description" {
			continue
		}
		raw := strings.TrimSpace(line[idx+1:])
		switch {
		case raw == ">" || raw == "|" || strings.HasPrefix(raw, ">-") || strings.HasPrefix(raw, "|-"):
			folded := strings.HasPrefix(raw, ">")
			parts := []string{}
			for j := i + 1; j < len(lines); j++ {
				next := strings.TrimSuffix(lines[j], "\r")
				if next == "" {
					if len(parts) > 0 {
						parts = append(parts, "")
					}
					continue
				}
				if !strings.HasPrefix(next, " ") && !strings.HasPrefix(next, "\t") {
					break
				}
				parts = append(parts, strings.TrimSpace(next))
				i = j
			}
			sep := "\n"
			if folded {
				sep = " "
			}
			out[key] = strings.TrimSpace(strings.Join(parts, sep))
		case strings.HasPrefix(raw, "'") || strings.HasPrefix(raw, "\""):
			var value string
			if err := yaml.Unmarshal([]byte(raw), &value); err == nil {
				out[key] = strings.TrimSpace(value)
			} else {
				out[key] = strings.Trim(strings.TrimSpace(raw), "'\"")
			}
		default:
			out[key] = raw
		}
	}
	return out
}

// splitFrontmatter removes a leading YAML frontmatter block and returns it as
// a map. Files without frontmatter are returned unchanged.
func splitFrontmatter(data []byte) (map[string]any, string) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(strings.TrimSuffix(lines[0], "\r")) != "---" {
		return nil, text
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		line := strings.TrimSpace(strings.TrimSuffix(lines[i], "\r"))
		if line == "---" || line == "..." {
			end = i
			break
		}
	}
	if end < 0 {
		return nil, text // unterminated block: treat the whole file as body
	}
	fm := map[string]any{}
	block := strings.Join(lines[1:end], "\n")
	if strings.TrimSpace(block) != "" {
		if err := yaml.Unmarshal([]byte(block), &fm); err != nil {
			fm = fallbackFields(lines[1:end])
		}
	}
	body := strings.Join(lines[end+1:], "\n")
	body = strings.TrimLeft(body, "\r\n")
	return fm, body
}

func fieldString(fm map[string]any, key string) string {
	v, ok := fm[key]
	if !ok {
		return ""
	}
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(s)
}

func bodyFileName(t domain.ResourceType, id string) string {
	switch t {
	case domain.TypeSkill:
		return "SKILL.md"
	default:
		return id + ".md"
	}
}

func harnesses(t domain.ResourceType) []domain.HarnessCapability {
	out := []domain.HarnessCapability{
		{Name: "opencode", Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureFrontmatter}},
		{Name: "claude", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}},
		{Name: "codex", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}},
		{Name: "cursor", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}},
	}
	switch t {
	case domain.TypeAgent:
		out[0].Features = append(out[0].Features, domain.FeatureTools, domain.FeaturePermissions)
		out[1].Features = append(out[1].Features, domain.FeatureTools)
		out[2].Features = append(out[2].Features, domain.FeatureTools)
		out[3] = domain.HarnessCapability{Name: "cursor", Strategy: domain.StrategyUnsupported}
	case domain.TypeCommand:
		out[0].Features = append(out[0].Features, domain.FeatureTools)
		out[3] = domain.HarnessCapability{Name: "cursor", Strategy: domain.StrategyUnsupported}
	case domain.TypeRule:
		out[0].Strategy = domain.StrategyDegraded
		out[1].Strategy = domain.StrategyNative
		out[3].Strategy = domain.StrategyNative
	}
	return out
}

func requirements(spec Spec) domain.Requirements {
	req := domain.Requirements{
		Languages: append([]string(nil), spec.Requirements.Languages...),
		Tools:     append([]string(nil), spec.Requirements.Tools...),
		Platforms: append([]string(nil), spec.Requirements.Platforms...),
	}
	parts := strings.Split(spec.Category, "/")
	if len(parts) >= 2 && parts[0] == "languages" {
		req.Languages = append(req.Languages, parts[1])
	}
	if len(parts) >= 2 && parts[0] == "general" && parts[1] == "git" {
		req.Tools = append(req.Tools, "git")
	}
	return req
}

func buildManifest(spec Spec, fm map[string]any, bodyName string) (domain.Manifest, error) {
	if !spec.Type.Valid() {
		return domain.Manifest{}, fmt.Errorf("seed: %s: invalid resource type %q", spec.ID, spec.Type)
	}
	name := fieldString(fm, "name")
	if name == "" {
		name = spec.Name
	}
	if name == "" {
		name = spec.ID
	}
	description := fieldString(fm, "description")
	if description == "" {
		description = spec.Description
	}
	if description == "" {
		return domain.Manifest{}, fmt.Errorf("seed: %s: no description in source or spec", spec.ID)
	}
	tags := append([]string(nil), spec.Tags...)
	if len(tags) == 0 {
		tags = append(tags, strings.Split(spec.Category, "/")...)
		tags = append(tags, string(spec.Type))
	}
	deps := make([]domain.Dependency, 0, len(spec.Dependencies))
	for _, id := range spec.Dependencies {
		deps = append(deps, domain.Dependency{ID: id, Constraint: ">=" + seedVersion})
	}
	m := domain.Manifest{
		ID:            spec.ID,
		Name:          name,
		Version:       seedVersion,
		Type:          spec.Type,
		Category:      spec.Category,
		Description:   description + " (source: " + sourceLabel(spec.Source.Root) + ")",
		Tags:          tags,
		Dependencies:  deps,
		Compatibility: domain.Compatibility{Harnesses: harnesses(spec.Type)},
		Files:         []string{bodyName},
		Requirements:  requirements(spec),
	}
	return m, nil
}

// marshalManifest emits the full canonical key set even when optional lists
// are empty, so every manifest has an explicit dependencies/requirements shape.
func marshalManifest(m domain.Manifest) ([]byte, error) {
	data, err := yaml.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("seed: marshal manifest: %w", err)
	}
	if len(m.Dependencies) == 0 {
		data = append(data, []byte("dependencies: []\n")...)
	}
	req := m.Requirements
	if len(req.Languages)+len(req.Tools)+len(req.Platforms) == 0 {
		data = append(data, []byte("requirements: {}\n")...)
	}
	return data, nil
}

func loadTracked(outputDir string) (map[string]bool, error) {
	data, err := os.ReadFile(filepath.Join(outputDir, trackedFileName))
	if errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("seed: read tracking file: %w", err)
	}
	var state trackedState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("seed: parse tracking file: %w", err)
	}
	out := make(map[string]bool, len(state.Files))
	for _, f := range state.Files {
		out[f] = true
	}
	return out, nil
}

func saveTracked(outputDir string, tracked map[string]bool) error {
	files := make([]string, 0, len(tracked))
	for f := range tracked {
		files = append(files, f)
	}
	sort.Strings(files)
	data, err := json.MarshalIndent(trackedState{Files: files}, "", "  ")
	if err != nil {
		return fmt.Errorf("seed: encode tracking file: %w", err)
	}
	data = append(data, '\n')
	path := filepath.Join(outputDir, trackedFileName)
	old, err := os.ReadFile(path)
	if err == nil && string(old) == string(data) {
		return nil // keep mtime stable for idempotent runs
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("seed: write tracking file: %w", err)
	}
	return nil
}

// writeManaged writes a file only when it is tracked as generated or when it
// does not yet exist. It reports whether the file is present afterwards.
func writeManaged(outputDir, rel string, data []byte, tracked map[string]bool) (bool, error) {
	path := filepath.Join(outputDir, filepath.FromSlash(rel))
	old, err := os.ReadFile(path)
	switch {
	case err == nil && !tracked[rel]:
		return false, nil // unrelated file: never overwrite
	case err == nil && string(old) == string(data):
		return true, nil
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("seed: read %s: %w", rel, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, fmt.Errorf("seed: create directory for %s: %w", rel, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return false, fmt.Errorf("seed: write %s: %w", rel, err)
	}
	tracked[rel] = true
	return true, nil
}

// Run regenerates the curated catalog into opts.OutputDir and returns the IDs
// that were fully placed. Missing or excluded sources are skipped; unrelated
// files in the output tree are never overwritten.
func Run(opts SeedOptions) ([]string, error) {
	if strings.TrimSpace(opts.OutputDir) == "" {
		return nil, errors.New("seed: OutputDir is required")
	}
	roots, err := sourceRoots(opts)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return nil, fmt.Errorf("seed: create output directory: %w", err)
	}
	tracked, err := loadTracked(opts.OutputDir)
	if err != nil {
		return nil, err
	}

	written := make([]string, 0, len(Curated()))
	seen := map[string]bool{}
	for _, spec := range Curated() {
		root, ok := roots[spec.Source.Root]
		if !ok || strings.TrimSpace(spec.ID) == "" {
			continue
		}
		relSource := filepath.ToSlash(filepath.Clean(filepath.FromSlash(spec.Source.Path)))
		if isExcluded(relSource) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relSource)))
		if err != nil {
			continue // source not available in this environment
		}
		fm, body := splitFrontmatter(data)
		bodyName := bodyFileName(spec.Type, spec.ID)
		manifest, err := buildManifest(spec, fm, bodyName)
		if err != nil {
			return nil, err
		}
		manifestYAML, err := marshalManifest(manifest)
		if err != nil {
			return nil, fmt.Errorf("seed: %s: %w", spec.ID, err)
		}
		sourceYAML, err := yaml.Marshal(sourceFile{
			Catalog: spec.Source.Root, Path: relSource, URL: "", Revision: "",
		})
		if err != nil {
			return nil, fmt.Errorf("seed: %s: marshal source: %w", spec.ID, err)
		}
		dir := filepath.ToSlash(filepath.Join(
			filepath.FromSlash(spec.Category), spec.Type.Plural(), spec.ID,
		))
		// Preflight: a resource whose target is occupied by an unrelated file
		// is skipped as a whole rather than written partially.
		occupied := false
		for _, name := range []string{"manifest.yaml", bodyName, "source.yaml"} {
			rel := dir + "/" + name
			if _, statErr := os.Stat(filepath.Join(opts.OutputDir, filepath.FromSlash(rel))); statErr == nil && !tracked[rel] {
				occupied = true
				break
			}
		}
		if occupied {
			continue
		}
		okManifest, err := writeManaged(opts.OutputDir, dir+"/manifest.yaml", manifestYAML, tracked)
		if err != nil {
			return nil, err
		}
		okBody, err := writeManaged(opts.OutputDir, dir+"/"+bodyName, []byte(body), tracked)
		if err != nil {
			return nil, err
		}
		okSource, err := writeManaged(opts.OutputDir, dir+"/source.yaml", sourceYAML, tracked)
		if err != nil {
			return nil, err
		}
		if okManifest && okBody && okSource && !seen[spec.ID] {
			seen[spec.ID] = true
			written = append(written, spec.ID)
		}
	}
	if err := saveTracked(opts.OutputDir, tracked); err != nil {
		return nil, err
	}
	sort.Strings(written)
	return written, nil
}
