// Package bulk imports whole configuration trees (skills, agents, commands,
// prompts, rules, workflows) into the canonical catalog, classifying each
// resource into a category and de-duplicating identifiers globally.
//
// It only ever overwrites files it wrote itself (tracked in
// .bulk-manifest.json). Anything else at a target path is left untouched and
// reported as skipped.
package bulk

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"gopkg.in/yaml.v3"
)

const (
	trackedFileName = ".bulk-manifest.json"
	manifestName    = "manifest.yaml"
	sourceName      = "source.yaml"
	version         = "0.1.0"
)

// Source is one configuration tree to import.
type Source struct {
	Name     string
	Root     string
	URL      string // optional remote provenance
	Revision string // optional remote revision
}

// Options configures a bulk import.
type Options struct {
	Sources   []Source
	OutputDir string
	Only      map[domain.ResourceType]bool // nil imports every type
	Paths     []string                     // limit to top-level source directories
	Category  string                       // optional category override for every resource
	DryRun    bool
}

// Report summarizes what was (or would be) imported.
type Report struct {
	Written    []string          `json:"written"`
	Skipped    []string          `json:"skipped"`
	Sanitized  map[string]int    `json:"sanitized,omitempty"`
	Renamed    map[string]string `json:"renamed"`
	ByCategory map[string]int    `json:"by_category"`
	ByType     map[string]int    `json:"by_type"`
}

// entry is one resource discovered in a source tree.
type entry struct {
	sourceName  string
	root        string
	path        string // absolute skill directory or single file
	isDir       bool
	typ         domain.ResourceType
	rawID       string
	description string
	name        string
	tags        []string
	bodyName    string // primary markdown file, relative to path for dirs
	keepName    bool   // preserve the source file name (non-markdown payloads)
	url         string // remote provenance
	revision    string // remote revision
	sanitized   int    // model-specific lines removed from markdown payloads
	duplicateOf string // id of an already-identical catalog resource
	categoryFix string // explicit category instead of classification

	id       string
	category string
}

// Run imports every matching resource from the configured sources.
func Run(opts Options) (Report, error) {
	report := Report{Renamed: map[string]string{}, ByCategory: map[string]int{}, ByType: map[string]int{}, Sanitized: map[string]int{}}
	if opts.OutputDir == "" {
		return report, errors.New("output directory is required")
	}
	if len(opts.Sources) == 0 {
		return report, errors.New("at least one source is required")
	}
	tracked, err := loadTracked(opts.OutputDir)
	if err != nil {
		return report, err
	}
	index, err := existingIndex(opts.OutputDir)
	if err != nil {
		return report, err
	}
	signatures, err := existingSignatures(opts.OutputDir)
	if err != nil {
		return report, err
	}
	var entries []entry
	for _, src := range opts.Sources {
		if src.Name == "" || src.Root == "" {
			return report, errors.New("source name and root are required")
		}
		found, err := scanSource(src, opts.Only, opts.Paths)
		if err != nil {
			return report, err
		}
		entries = append(entries, found...)
	}
	assignIDs(entries, &report, index, tracked, signatures)
	if opts.Category != "" {
		for i := range entries {
			if entries[i].duplicateOf == "" {
				entries[i].category = opts.Category
			}
		}
	}
	for i := range entries {
		e := &entries[i]
		report.ByType[string(e.typ)]++
		report.ByCategory[e.category]++
		if e.duplicateOf != "" {
			report.Skipped = append(report.Skipped, e.relDir()+" is identical to "+e.duplicateOf)
			continue
		}
		if opts.DryRun {
			report.Written = append(report.Written, e.id)
			continue
		}
		written, skip, err := writeEntry(opts.OutputDir, e, tracked)
		if err != nil {
			return report, err
		}
		if skip != "" {
			report.Skipped = append(report.Skipped, skip)
			continue
		}
		report.Written = append(report.Written, e.id)
		if e.sanitized > 0 {
			report.Sanitized[e.id] = e.sanitized
		}
		tracked.Resources[e.relDir()] = trackedResource{Files: written, Source: e.sourceName, Type: string(e.typ)}
	}
	if !opts.DryRun {
		if err := saveTracked(opts.OutputDir, tracked); err != nil {
			return report, err
		}
	}
	sort.Strings(report.Written)
	sort.Strings(report.Skipped)
	return report, nil
}

func (e entry) relDir() string {
	return filepath.ToSlash(filepath.Join(e.category, e.typ.Plural(), e.id))
}

func assignIDs(entries []entry, report *Report, index map[string]string, tracked trackedFile, signatures map[string]string) {
	batchUsed := map[string]bool{}
	batchSigs := map[string]string{}
	for i := range entries {
		e := &entries[i]
		// An existing id is reusable only when it belongs to a resource this
		// same source and type already wrote; anything else is a collision.
		used := map[string]bool{}
		for id, dir := range index {
			t := tracked.Resources[dir]
			if t.Source == e.sourceName && t.Type == string(e.typ) {
				continue
			}
			used[id] = true
		}
		for id := range batchUsed {
			used[id] = true
		}
		base := normalizeID(e.rawID)
		if base == "" {
			base = string(e.typ)
		}
		if sig, err := entrySignature(*e); err == nil && sig != "" {
			if id, ok := signatures[sig]; ok {
				e.id = id
				e.category = ""
				e.duplicateOf = id
				continue
			}
			if id, ok := batchSigs[sig]; ok {
				e.duplicateOf = id
				e.id = id
				continue
			}
			batchSigs[sig] = base
		}
		id := base
		if used[id] {
			id = base + "-" + string(e.typ)
			for n := 2; used[id]; n++ {
				id = fmt.Sprintf("%s-%s-%d", base, e.typ, n)
			}
		}
		if id != base {
			report.Renamed[base+" ("+e.sourceName+")"] = id
		}
		batchUsed[id] = true
		e.id = id
		switch {
		case e.categoryFix != "":
			e.category = e.categoryFix
		case e.typ == domain.TypeAutomation:
			e.category = "automation/" + id
		default:
			e.category = classify(id, e.description, e.tags)
		}
	}
}

// existingSignatures maps a payload signature to the id of the resource that
// already has that exact payload, so re-imports never create duplicates.
func existingSignatures(outputDir string) (map[string]string, error) {
	sigs := map[string]string{}
	err := filepath.WalkDir(outputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != manifestName {
			return nil
		}
		dir := filepath.Dir(path)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m struct {
			ID    string   `yaml:"id"`
			Files []string `yaml:"files"`
		}
		if err := yaml.Unmarshal(data, &m); err != nil || m.ID == "" {
			return nil
		}
		h := newHasher()
		for _, f := range sortedCopy(m.Files) {
			content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
			if err != nil {
				return nil
			}
			h.add(f, content)
		}
		sigs[h.sum()] = m.ID
		return nil
	})
	if os.IsNotExist(err) {
		return sigs, nil
	}
	return sigs, err
}

// entrySignature hashes the payload an entry would write.
func entrySignature(e entry) (string, error) {
	content, _, err := prepareFiles(e)
	if err != nil {
		return "", err
	}
	h := newHasher()
	for _, name := range sortedCopy(keys(content)) {
		h.add(name, content[name])
	}
	return h.sum(), nil
}

// existingIndex maps every id already present in the catalog to its resource
// directory (relative to the catalog root).
func existingIndex(outputDir string) (map[string]string, error) {
	index := map[string]string{}
	err := filepath.WalkDir(outputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != manifestName {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var m struct {
			ID string `yaml:"id"`
		}
		if err := yaml.Unmarshal(data, &m); err != nil || m.ID == "" {
			return nil
		}
		rel, err := filepath.Rel(outputDir, filepath.Dir(path))
		if err != nil {
			return err
		}
		index[m.ID] = filepath.ToSlash(rel)
		return nil
	})
	if os.IsNotExist(err) {
		return index, nil
	}
	return index, err
}

func normalizeID(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	dash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case r == '.' || r == '_' || r == ' ' || r == '-' || r == '/':
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

func humanize(id string) string {
	words := strings.Split(id, "-")
	for i, w := range words {
		if w == "" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}

var excludedDirs = map[string]bool{
	"node_modules": true, "dist": true, "sessions": true, ".git": true,
	"hooks": true, "__pycache__": true, ".venv": true, "venv": true,
	"target": true, "build": true,
}

var excludedFiles = map[string]bool{
	"auth.json": true, "settings.json": true, "models-store.json": true,
	"service.json": true, "cli.json": true, "ecc-install-state.json": true,
	"package-lock.json": true, "bun.lock": true, "package.json": true,
	"tsconfig.json": true,
}

func excludedFile(name string) bool {
	if excludedFiles[name] {
		return true
	}
	if strings.HasPrefix(name, ".") {
		return name != ".env.example"
	}
	return strings.HasSuffix(name, ".lock") || strings.HasSuffix(name, ".pyc") || name == ".DS_Store"
}

func excludedDir(name string) bool { return excludedDirs[name] }

func scanSource(src Source, only map[domain.ResourceType]bool, paths []string) ([]entry, error) {
	info, err := os.Stat(src.Root)
	if err != nil {
		return nil, fmt.Errorf("source %s: %w", src.Name, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("source %s: %s is not a directory", src.Name, src.Root)
	}
	want := func(t domain.ResourceType) bool { return only == nil || only[t] }
	allowed := func(dir string) bool {
		if len(paths) == 0 {
			return true
		}
		for _, p := range paths {
			if p == dir || strings.HasPrefix(dir, p+"/") || strings.HasPrefix(p, dir+"/") {
				return true
			}
		}
		return false
	}
	var out []entry
	add := func(e entry) { out = append(out, e) }

	if want(domain.TypeSkill) && allowed("skills") {
		dirs, err := os.ReadDir(filepath.Join(src.Root, "skills"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, d := range dirs {
			if !d.IsDir() || excludedDir(d.Name()) || !allowed("skills/"+d.Name()) {
				continue
			}
			dir := filepath.Join(src.Root, "skills", d.Name())
			body := primaryMarkdown(dir)
			if body == "" {
				continue
			}
			meta, _ := readMeta(filepath.Join(dir, body))
			add(newEntry(src, dir, true, domain.TypeSkill, d.Name(), body, meta))
		}
	}
	for _, kind := range []struct {
		dir string
		typ domain.ResourceType
	}{
		{"agents", domain.TypeAgent},
		{"commands", domain.TypeCommand},
		{"instructions", domain.TypeRule},
	} {
		if !want(kind.typ) || !allowed(kind.dir) {
			continue
		}
		files, err := markdownFiles(filepath.Join(src.Root, kind.dir))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, kind.typ, id, filepath.Base(f), meta))
		}
	}
	// prompts/ is the legacy command form; only scan it when the source has no
	// commands/ directory (otherwise both copies would collide and one renamed).
	if want(domain.TypeCommand) && allowed("prompts") && !exists(filepath.Join(src.Root, "commands")) {
		files, err := markdownFiles(filepath.Join(src.Root, "prompts"))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, domain.TypeCommand, id, filepath.Base(f), meta))
		}
	}
	// Inline agents are stored as plain-text system prompts.
	if want(domain.TypeAgent) && allowed("prompts") {
		files, err := filesWithExt(filepath.Join(src.Root, "prompts", "agents"), ".txt")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			add(newEntry(src, f, false, domain.TypeAgent, id, filepath.Base(f), nil))
		}
	}
	if want(domain.TypeRule) && allowed("rules") {
		groups, err := os.ReadDir(filepath.Join(src.Root, "rules"))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		for _, g := range groups {
			if !g.IsDir() {
				continue
			}
			files, err := markdownFiles(filepath.Join(src.Root, "rules", g.Name()))
			if err != nil {
				return nil, err
			}
			for _, f := range files {
				meta, _ := readMeta(f)
				id := g.Name() + "-" + strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
				e := newEntry(src, f, false, domain.TypeRule, id, filepath.Base(f), meta)
				e.categoryFix = "rules/" + g.Name()
				add(e)
			}
		}
	}
	if want(domain.TypeRule) && allowed("contexts") {
		files, err := markdownFiles(filepath.Join(src.Root, "contexts"))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			meta, _ := readMeta(f)
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeRule, id, filepath.Base(f), meta)
			e.categoryFix = "contexts"
			add(e)
		}
	}
	if want(domain.TypeWorkflow) && allowed("workflows") {
		files, err := filesWithExt(filepath.Join(src.Root, "workflows"), ".js")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeWorkflow, id, filepath.Base(f), nil)
			e.categoryFix = "workflows"
			e.keepName = true
			add(e)
		}
	}
	if want(domain.TypeAutomation) && allowed("mcp-configs") {
		files, err := filesWithExt(filepath.Join(src.Root, "mcp-configs"), ".json")
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			id := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f))
			e := newEntry(src, f, false, domain.TypeAutomation, id, filepath.Base(f), nil)
			e.categoryFix = "mcp"
			e.keepName = true
			add(e)
		}
	}
	if want(domain.TypeRule) && allowed("AGENTS.md") && exists(filepath.Join(src.Root, "AGENTS.md")) {
		f := filepath.Join(src.Root, "AGENTS.md")
		meta, _ := readMeta(f)
		add(newEntry(src, f, false, domain.TypeRule, src.Name+"-agents-md", "AGENTS.md", meta))
	}
	if want(domain.TypeAutomation) {
		for _, dir := range []string{"hooks", "plugins"} {
			if !allowed(dir) {
				continue
			}
			path := filepath.Join(src.Root, dir)
			if !exists(path) {
				continue
			}
			add(entry{sourceName: src.Name, root: src.Root, path: path, isDir: true, typ: domain.TypeAutomation, rawID: dir})
		}
	}
	if want(domain.TypeWorkflow) && allowed("WORKFLOW-GUIDE.md") && exists(filepath.Join(src.Root, "WORKFLOW-GUIDE.md")) {
		f := filepath.Join(src.Root, "WORKFLOW-GUIDE.md")
		meta, _ := readMeta(f)
		add(newEntry(src, f, false, domain.TypeWorkflow, src.Name+"-workflow", "WORKFLOW-GUIDE.md", meta))
	}
	return out, nil
}

func newEntry(src Source, path string, isDir bool, typ domain.ResourceType, rawID, body string, meta map[string]interface{}) entry {
	e := entry{
		sourceName: src.Name, root: src.Root, path: path, isDir: isDir,
		typ: typ, rawID: rawID, bodyName: body,
		url:         src.URL,
		revision:    src.Revision,
		description: metaString(meta, "description"),
		name:        metaString(meta, "name"),
		tags:        metaStrings(meta, "tags"),
	}
	if e.rawID == "" {
		e.rawID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return e
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func markdownFiles(dir string) ([]string, error) { return filesWithExt(dir, ".md") }

func filesWithExt(dir, ext string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, d := range entries {
		if d.IsDir() || excludedFile(d.Name()) || filepath.Ext(d.Name()) != ext {
			continue
		}
		out = append(out, filepath.Join(dir, d.Name()))
	}
	sort.Strings(out)
	return out, nil
}

func primaryMarkdown(dir string) string {
	if exists(filepath.Join(dir, "SKILL.md")) {
		return "SKILL.md"
	}
	files, err := markdownFiles(dir)
	if err != nil || len(files) == 0 {
		return ""
	}
	return filepath.Base(files[0])
}

func readMeta(path string) (map[string]interface{}, string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, ""
	}
	return parseFrontmatter(data)
}

func parseFrontmatter(data []byte) (map[string]interface{}, string) {
	s := string(data)
	if !strings.HasPrefix(s, "---\n") {
		return map[string]interface{}{}, s
	}
	rest := s[len("---\n"):]
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return map[string]interface{}{}, s
	}
	fm := rest[:idx]
	body := strings.TrimLeft(rest[idx+len("\n---"):], "\n")
	var meta map[string]interface{}
	if err := yaml.Unmarshal([]byte(fm), &meta); err == nil && meta != nil {
		return meta, body
	}
	return fallbackParse(fm), body
}

func fallbackParse(fm string) map[string]interface{} {
	meta := map[string]interface{}{}
	key := ""
	for _, line := range strings.Split(fm, "\n") {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if key != "" {
				meta[key] = strings.TrimSpace(fmt.Sprint(meta[key]) + " " + strings.TrimSpace(line))
			}
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if v == ">" || v == "|" {
			v = ""
		}
		meta[key] = v
	}
	return meta
}

func metaString(meta map[string]interface{}, key string) string {
	if v, ok := meta[key]; ok {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}

func metaStrings(meta map[string]interface{}, key string) []string {
	v, ok := meta[key]
	if !ok {
		return nil
	}
	var out []string
	switch t := v.(type) {
	case []interface{}:
		for _, item := range t {
			out = append(out, strings.TrimSpace(fmt.Sprint(item)))
		}
	case []string:
		out = append(out, t...)
	case string:
		for _, part := range strings.Split(t, ",") {
			out = append(out, strings.TrimSpace(part))
		}
	}
	return out
}

type rule struct {
	category string
	re       *regexp.Regexp
}

// categoryRules are ordered by precedence: on equal scores the earlier rule wins.
var categoryRules = []rule{
	{"languages/go", regexp.MustCompile(`(?i)\b(golang|go)\b|gorm|gin-gonic`)},
	{"languages/rust", regexp.MustCompile(`(?i)\brust\b|tokio|cargo`)},
	{"languages/java", regexp.MustCompile(`(?i)\bjava\b|spring|jpa|hibernate|quarkus|maven|gradle|mybatis`)},
	{"languages/kotlin", regexp.MustCompile(`(?i)kotlin|android|jetpack`)},
	{"languages/swift", regexp.MustCompile(`(?i)\bswift\b|swiftui|xcode|foundationmodels`)},
	{"languages/typescript", regexp.MustCompile(`(?i)typescript|javascript|\breact\b|\bvue\b|next\.?js|nuxt|\bnode\b|angular|vite|frontend|jsx|tsx`)},
	{"languages/python", regexp.MustCompile(`(?i)python|django|fastapi|\bflask\b|pandas|pytest`)},
	{"languages/csharp", regexp.MustCompile(`(?i)c#|csharp|\.net\b|dotnet|asp\.net|\bfsharp\b|\bf#\b`)},
	{"languages/dart", regexp.MustCompile(`(?i)flutter|\bdart\b`)},
	{"languages/php", regexp.MustCompile(`(?i)\bphp\b|laravel`)},
	{"languages/ruby", regexp.MustCompile(`(?i)\bruby\b|rails`)},
	{"languages/cpp", regexp.MustCompile(`(?i)c\+\+|cpp|cmake`)},
	{"testing", regexp.MustCompile(`(?i)\btest(s|ing)?\b|\btdd\b|\be2e\b|playwright|coverage|jest|vitest|regression`)},
	{"security", regexp.MustCompile(`(?i)security|auth\b|owasp|vulnerab|threat|hipaa|compliance|encrypt|secret`)},
	{"ai-llm", regexp.MustCompile(`(?i)\bllm\b|\brag\b|prompt|\bagent(s|ic)?\b|eval|machine-learning|\bml\b|pytorch|embedding|vector|openai|anthropic|\bmcp\b`)},
	{"devops", regexp.MustCompile(`(?i)docker|kubernetes|k8s|terraform|ci-?cd|deploy|observability|grafana|prometheus|pipeline|github-actions`)},
	{"databases", regexp.MustCompile(`(?i)database|postgres|mysql|redis|mongo|clickhouse|\bsql\b|prisma|supabase`)},
	{"code-review", regexp.MustCompile(`(?i)review|audit`)},
	{"planning", regexp.MustCompile(`(?i)plan(ning)?|spec(ification)?|\bprd\b|requirement|estimat|brainstorm`)},
	{"engineering", regexp.MustCompile(`(?i)architecture|architect|clean-code|design-pattern|refactor|performance|code-quality|standards|engineering|simplif`)},
	{"general/git", regexp.MustCompile(`(?i)\bgit\b|commit|changelog|branch`)},
	{"general/documentation", regexp.MustCompile(`(?i)\bdocs?\b|documentation|readme|writing|markdown`)},
	{"general/debugging", regexp.MustCompile(`(?i)debug|troubleshoot|diagnos`)},
	{"general/research", regexp.MustCompile(`(?i)research|search|lookup`)},
}

// classify scores each rule against id, tags and description and returns the
// best category. A weak match falls back to engineering.
func classify(id, description string, tags []string) string {
	tagText := strings.Join(tags, " ")
	best, bestScore := "engineering", 0
	for _, r := range categoryRules {
		score := 0
		if r.re.MatchString(id) {
			score += 3
		}
		if r.re.MatchString(tagText) {
			score += 2
		}
		if r.re.MatchString(description) {
			score++
		}
		if score > bestScore {
			best, bestScore = r.category, score
		}
	}
	if bestScore < 2 {
		return "engineering"
	}
	return best
}

func writeEntry(outputDir string, e *entry, tracked trackedFile) ([]string, string, error) {
	relDir := e.relDir()
	resourceDir := filepath.Join(outputDir, filepath.FromSlash(relDir))
	previous := map[string]bool{}
	for _, f := range tracked.Resources[relDir].Files {
		previous[f] = true
	}
	content, primaryTarget, err := prepareFiles(*e)
	if err != nil {
		return nil, "", err
	}
	for name := range content {
		target := filepath.Join(resourceDir, filepath.FromSlash(name))
		if exists(target) && !previous[name] {
			return nil, relDir + ": " + name + " already exists and is not managed", nil
		}
	}
	written := make([]string, 0, len(content))
	names := sortedCopy(keys(content))
	for _, name := range names {
		if err := fsx.WriteFile(resourceDir, name, content[name], 0o644); err != nil {
			return nil, "", err
		}
		written = append(written, name)
	}
	m := domain.Manifest{
		ID: e.id, Name: displayName(*e), Version: version, Type: e.typ,
		Category: e.category, Description: description(*e), Tags: tags(*e),
		Files: sortedWithFirst(written, primaryTarget),
	}
	if lang, ok := language(e.category); ok {
		m.Requirements.Languages = []string{lang}
	}
	if e.typ == domain.TypeAutomation {
		m.Compatibility = compatibility(*e)
	}
	manifestData, err := yaml.Marshal(m)
	if err != nil {
		return nil, "", err
	}
	if err := fsx.WriteFile(resourceDir, manifestName, manifestData, 0o644); err != nil {
		return nil, "", err
	}
	sourceFields := map[string]string{
		"catalog": e.sourceName,
		"path":    filepath.ToSlash(relTo(e.root, e.path)),
	}
	if e.url != "" {
		sourceFields["url"] = e.url
	}
	if e.revision != "" {
		sourceFields["revision"] = e.revision
	}
	sourceData, err := yaml.Marshal(sourceFields)
	if err != nil {
		return nil, "", err
	}
	if err := fsx.WriteFile(resourceDir, sourceName, sourceData, 0o644); err != nil {
		return nil, "", err
	}
	return written, "", nil
}

// prepareFiles reads the entry's source payload, strips frontmatter from the
// primary file and model-specific instructions from markdown, and returns the
// final file contents plus the primary target name.
func prepareFiles(e entry) (map[string][]byte, string, error) {
	sources, primaryTarget, err := sourceFiles(e)
	if err != nil {
		return nil, "", err
	}
	body := ""
	if primaryTarget != "" {
		data, err := os.ReadFile(sources[primaryTarget])
		if err != nil {
			return nil, "", fmt.Errorf("read %s: %w", sources[primaryTarget], err)
		}
		_, body = parseFrontmatter(data)
	}
	out := make(map[string][]byte, len(sources))
	for name, src := range sources {
		content, err := os.ReadFile(src)
		if err != nil {
			return nil, "", err
		}
		if name == primaryTarget {
			content = []byte(body)
		}
		if strings.HasSuffix(name, ".md") {
			sanitized, _ := stripModelLines(string(content))
			content = []byte(sanitized)
		}
		out[name] = content
	}
	return out, primaryTarget, nil
}

// hasher builds a stable payload signature.
type hasher struct {
	parts []string
}

func newHasher() *hasher { return &hasher{} }

func (h *hasher) add(name string, content []byte) {
	h.parts = append(h.parts, name+"\x00"+fmt.Sprintf("%x", sha256.Sum256(content)))
}

func (h *hasher) sum() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(h.parts, "\n"))))
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func sortedCopy(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

// sourceFiles maps target file names to absolute source paths and returns the
// primary target name.
func sourceFiles(e entry) (map[string]string, string, error) {
	sources := map[string]string{}
	if !e.isDir {
		if e.keepName {
			sources[e.bodyName] = e.path
			return sources, e.bodyName, nil
		}
		target := normalizeID(strings.TrimSuffix(e.bodyName, filepath.Ext(e.bodyName)))
		if target == "" {
			target = e.id
		}
		sources[target+".md"] = e.path
		return sources, target + ".md", nil
	}
	var files []string
	err := filepath.WalkDir(e.path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != e.path && excludedDir(name) {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || excludedFile(name) {
			return nil
		}
		rel, err := filepath.Rel(e.path, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	for _, f := range files {
		sources[f] = filepath.Join(e.path, filepath.FromSlash(f))
	}
	return sources, e.bodyName, nil
}

// modelName matches a token naming a specific model or model family.
var modelName = regexp.MustCompile(`(?i)\b(opus|sonnet|haiku|fable|gpt-?[0-9][\w.-]*|o[134](-mini)?|gemini[- ]?[0-9][\w.-]*|claude-[\w.-]+|llama[- ]?[0-9][\w.-]*|mistral[\w.-]*|deepseek[\w.-]*|command-r[\w.-]*)\b`)

// modelAssignment matches an inline model pin such as `model: "opencode/x"`.
var modelAssignment = regexp.MustCompile(`(?i)\(?\s*(with\s+|using\s+)?model[:=]\s*("[^"]*"|'[^']*'|\x60[^\x60]*\x60|[\w./:-]+)`)

// modelPhrase matches "with the Opus model", "runs on Sonnet", "using GPT-5".
var modelPhrase = regexp.MustCompile(`(?i)\b(with|using|on|via)\s+(the\s+)?(model\s+)?["\x60]?(claude|gpt|gemini|opus|sonnet|haiku|fable|o[134]|llama|mistral|deepseek)[\w./ -]*["\x60]?`)

// stripModelLines removes model-specific instructions from markdown. Inline
// model pins are cut out first; a line is dropped only when a specific model
// name still remains after that.
func stripModelLines(text string) (string, int) {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	removed := 0
	for _, line := range lines {
		clean := modelAssignment.ReplaceAllString(line, "")
		clean = modelPhrase.ReplaceAllString(clean, "")
		if modelName.MatchString(clean) {
			removed++
			continue
		}
		if clean != line {
			removed++
		}
		out = append(out, clean)
	}
	return strings.Join(out, "\n"), removed
}

func displayName(e entry) string {
	if e.name != "" {
		return e.name
	}
	return humanize(e.id)
}

func description(e entry) string {
	if e.description != "" {
		return e.description
	}
	return fmt.Sprintf("Imported %s from %s", e.typ, e.sourceName)
}

func tags(e entry) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(v string) {
		v = strings.TrimSpace(strings.ToLower(v))
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, t := range e.tags {
		add(t)
	}
	add(string(e.typ))
	add(e.sourceName)
	for _, part := range strings.Split(e.category, "/") {
		add(part)
	}
	sort.Strings(out)
	return out
}

func compatibility(e entry) domain.Compatibility {
	h := domain.HarnessCapability{Name: e.sourceName, Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}}
	if e.typ == domain.TypeAutomation {
		return domain.Compatibility{Harnesses: []domain.HarnessCapability{{
			Name: e.sourceName, Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureHooks},
		}}}
	}
	switch e.sourceName {
	case "opencode":
		h = domain.HarnessCapability{Name: "opencode", Strategy: domain.StrategyNative, Features: []domain.Feature{domain.FeatureFrontmatter, domain.FeatureTools, domain.FeaturePermissions}}
	case "agents":
		h = domain.HarnessCapability{Name: "agentsmd", Strategy: domain.StrategyDegraded, Features: []domain.Feature{domain.FeatureFrontmatter}}
	}
	return domain.Compatibility{Harnesses: []domain.HarnessCapability{h}}
}

func language(category string) (string, bool) {
	parts := strings.Split(category, "/")
	if len(parts) == 2 && parts[0] == "languages" {
		return parts[1], true
	}
	return "", false
}

func relTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func sortedWithFirst(files []string, first string) []string {
	out := make([]string, 0, len(files))
	if contains(files, first) {
		out = append(out, first)
	}
	for _, f := range files {
		if f != first {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return files
	}
	return out
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func loadTracked(outputDir string) (trackedFile, error) {
	t := trackedFile{Version: 2, Resources: map[string]trackedResource{}}
	data, err := os.ReadFile(filepath.Join(outputDir, trackedFileName))
	if os.IsNotExist(err) {
		return t, nil
	}
	if err != nil {
		return t, err
	}
	var raw struct {
		Version   int                        `json:"version"`
		Resources map[string]json.RawMessage `json:"resources"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return t, fmt.Errorf("parse %s: %w", trackedFileName, err)
	}
	for dir, msg := range raw.Resources {
		var rec trackedResource
		if err := json.Unmarshal(msg, &rec); err == nil && rec.Files != nil {
			t.Resources[dir] = rec
			continue
		}
		var files []string
		if err := json.Unmarshal(msg, &files); err == nil {
			t.Resources[dir] = trackedResource{Files: files}
		}
	}
	return t, nil
}

func saveTracked(outputDir string, t trackedFile) error {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return fsx.WriteFile(outputDir, trackedFileName, append(data, '\n'), 0o644)
}

type trackedFile struct {
	Version   int                        `json:"version"`
	Resources map[string]trackedResource `json:"resources"` // resource dir -> record
}

type trackedResource struct {
	Files  []string `json:"files"`
	Source string   `json:"source"`
	Type   string   `json:"type"`
}
