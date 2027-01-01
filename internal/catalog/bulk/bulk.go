// It only ever overwrites files it wrote itself (tracked in
// .bulk-manifest.json). Anything else at a target path is left untouched and
// reported as skipped.
package bulk

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
	"github.com/Hassan-ach/bagent/internal/fsx"
	"github.com/Hassan-ach/bagent/internal/meta"
	"gopkg.in/yaml.v3"
)

const (
	trackedFileName = ".bulk-manifest.json"
	manifestName    = "manifest.yaml"
	sourceName      = "source.yaml"
	version         = "0.1.0"
)

type Source struct {
	Name     string
	Root     string
	URL      string
	Revision string
}

type Options struct {
	Sources   []Source
	OutputDir string
	Only      map[domain.ResourceType]bool
	Paths     []string
	Category  string

	Flat   bool
	DryRun bool
	// Verbatim keeps the text as the source wrote it. Without it, lines that
	// name an AI model are removed, which seeding wants.
	Verbatim bool
}

type Report struct {
	Written    []string          `json:"written"`
	Skipped    []string          `json:"skipped"`
	Sanitized  map[string]int    `json:"sanitized,omitempty"`
	Renamed    map[string]string `json:"renamed"`
	ByCategory map[string]int    `json:"by_category"`
	ByType     map[string]int    `json:"by_type"`
}

type entry struct {
	sourceName  string
	root        string
	path        string
	isDir       bool
	typ         domain.ResourceType
	rawID       string
	description string
	name        string
	tags        []string
	bodyName    string
	keepName    bool
	url         string
	revision    string
	sanitized   int
	verbatim    bool
	duplicateOf string
	categoryFix string

	id       string
	category string
}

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
		for i := range found {
			found[i].verbatim = opts.Verbatim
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
		if e.duplicateOf != "" {
			report.Skipped = append(report.Skipped, e.relDir(opts.Flat)+" is identical to "+e.duplicateOf)
			continue
		}
		if opts.DryRun {
			report.Written = append(report.Written, e.id)
			report.ByType[string(e.typ)]++
			report.ByCategory[e.category]++
			continue
		}
		written, skip, err := writeEntry(opts.OutputDir, e, tracked, opts.Flat)
		if err != nil {
			return report, err
		}
		if skip != "" {
			report.Skipped = append(report.Skipped, skip)
			continue
		}
		report.Written = append(report.Written, e.id)
		report.ByType[string(e.typ)]++
		report.ByCategory[e.category]++
		if e.sanitized > 0 {
			report.Sanitized[e.id] = e.sanitized
		}
		tracked.Resources[e.relDir(opts.Flat)] = trackedResource{Files: written, Source: e.sourceName, Type: string(e.typ)}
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

func (e entry) relDir(flat bool) string {
	if flat {
		return filepath.ToSlash(filepath.Join(e.typ.Plural(), e.id))
	}
	return filepath.ToSlash(filepath.Join(e.category, e.typ.Plural(), e.id))
}

func assignIDs(entries []entry, report *Report, index map[string]string, tracked trackedFile, signatures map[string]string) {
	batchUsed := map[string]bool{}
	batchSigs := map[string]string{}
	for i := range entries {
		e := &entries[i]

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
		base := meta.NormalizeID(e.rawID)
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

func writeEntry(outputDir string, e *entry, tracked trackedFile, flat bool) ([]string, string, error) {
	relDir := e.relDir(flat)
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
		_, body = meta.SplitLenient(data)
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
		if !e.verbatim && strings.HasSuffix(name, ".md") {
			sanitized, _ := stripModelLines(string(content))
			content = []byte(sanitized)
		}
		out[name] = content
	}
	return out, primaryTarget, nil
}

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

func sourceFiles(e entry) (map[string]string, string, error) {
	sources := map[string]string{}
	if !e.isDir {
		if e.keepName {
			sources[e.bodyName] = e.path
			return sources, e.bodyName, nil
		}
		target := meta.NormalizeID(strings.TrimSuffix(e.bodyName, filepath.Ext(e.bodyName)))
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

func relTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return rel
}

func sortedWithFirst(files []string, first string) []string {
	out := make([]string, 0, len(files))
	if slices.Contains(files, first) {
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
