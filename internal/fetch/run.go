package fetch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/Hassan-ach/bagent/internal/domain"
)

// RunOptions configures the fetch command orchestration: clone, scan, select,
// choose a destination, and import the selected findings.
type RunOptions struct {
	URL         string
	Ref         string
	Refresh     bool
	CacheDir    string // clone cache override (tests)
	To          string
	Yes         bool
	JSON        bool
	CatalogDir  string
	ProjectRoot string
	Workspace   bool
	// Types limits the import to these resource types. Empty means every
	// detected type.
	Types []domain.ResourceType

	// Pick selects findings interactively and returns the destination.
	Pick func(findings []Finding) ([]Finding, string, error)
	// Prompt is the numbered fallback used outside a TTY.
	Prompt func(findings []Finding, defaultTo string) ([]Finding, string, error)
	// ChooseCategory picks the catalog category. Nil means use "general".
	ChooseCategory func() (string, error)
}

// RunResult describes what RunCLI did.
type RunResult struct {
	Clone          CloneResult
	Findings       []Finding
	Dest           string // catalog, project, preview, cancel
	DryRun         bool
	Selected       int
	SelectedIDs    []string
	InstallCatalog string // project-local catalog to install from (project destination)
	TempDir        string // staged directory the caller must remove
	Report         ImportReport
	ListOnly       bool
}

// RunCLI performs the non-presentation half of `bagent fetch`. Selection and
// category choice are injected by the CLI so the fetch package stays free of
// terminal and Cobra dependencies.
func RunCLI(ctx context.Context, opts RunOptions) (RunResult, error) {
	var res RunResult
	if opts.To != "" && opts.To != "catalog" && opts.To != "project" {
		return res, fmt.Errorf("invalid --to %q: use catalog or project", opts.To)
	}
	clone, err := Clone(ctx, opts.URL, CloneOptions{Ref: opts.Ref, Refresh: opts.Refresh, CacheDir: opts.CacheDir})
	if err != nil {
		return res, err
	}
	res.Clone = clone
	findings, err := Scan(clone.Dir)
	if err != nil {
		return res, err
	}
	if len(opts.Types) > 0 {
		kept := make([]Finding, 0, len(findings))
		for _, f := range findings {
			if containsType(opts.Types, f.Type) {
				kept = append(kept, f)
			}
		}
		findings = kept
		if len(findings) == 0 {
			return res, fmt.Errorf("no importable resources of type %s found in %s", typeList(opts.Types), clone.Source.Name())
		}
	}
	res.Findings = findings
	if len(findings) == 0 {
		return res, fmt.Errorf("no importable resources found in %s", clone.Source.Name())
	}

	var selected []Finding
	dest := opts.To
	switch {
	case opts.JSON && !opts.Yes:
		res.ListOnly = true
		return res, nil
	case opts.Yes:
		selected = findings
	case opts.Pick != nil:
		selected, dest, err = opts.Pick(findings)
		if err != nil {
			return res, err
		}
	case opts.Prompt != nil:
		selected, dest, err = opts.Prompt(findings, opts.To)
		if err != nil {
			return res, err
		}
	default:
		return res, fmt.Errorf("no selection mode available")
	}
	res.Dest = dest
	res.Selected = len(selected)
	res.SelectedIDs = make([]string, 0, len(selected))
	for _, f := range selected {
		res.SelectedIDs = append(res.SelectedIDs, f.ID)
	}
	if dest == "" || dest == "cancel" {
		return res, nil
	}
	if len(selected) == 0 {
		return res, nil
	}

	importOpts := ImportOptions{
		Root: clone.Dir, Source: clone.Source, Revision: clone.Revision,
		Findings: selected,
	}
	res.DryRun = dest == "preview"
	switch dest {
	case "project":
		if !opts.Workspace {
			return res, fmt.Errorf("%s is not a bagent workspace (missing .agents/config.yaml); run `bagent init` first", opts.ProjectRoot)
		}
		// Import beside the installed copies: .agents/<plural>/<id> carries
		// the payload, manifest.yaml and source.yaml, so harnesses and
		// sync/update/doctor resolve the same tree without a second catalog.
		local := filepath.Join(opts.ProjectRoot, ".agents")
		res.InstallCatalog = local
		importOpts.CatalogDir = local
		importOpts.Flat = true
		// The project owns this catalog, so a re-fetch of the same source
		// updates its resources instead of writing -src duplicates.
		importOpts.ReplaceSameOrigin = true
	case "catalog":
		category := "general"
		if opts.ChooseCategory != nil {
			category, err = opts.ChooseCategory()
			if err != nil {
				return res, err
			}
		}
		if category == "" {
			res.Dest = "cancel"
			return res, nil
		}
		importOpts.CatalogDir, importOpts.Category = opts.CatalogDir, category
	default: // preview
		tmp, err := os.MkdirTemp("", "bagent-preview-*")
		if err != nil {
			return res, err
		}
		res.TempDir = tmp
		importOpts.CatalogDir, importOpts.DryRun = tmp, true
	}
	report, err := Import(importOpts)
	if err != nil {
		return res, err
	}
	res.Report = report
	return res, nil
}

// ParseTypes parses repeatable --type values (singular or plural, comma
// separated) into resource types.
func ParseTypes(values []string) ([]domain.ResourceType, error) {
	seen := map[domain.ResourceType]bool{}
	var out []domain.ResourceType
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			t, err := domain.ParseResourceType(part)
			if err != nil {
				return nil, fmt.Errorf("invalid --type %q: use skill, agent, command, rule, workflow or automation", part)
			}
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out, nil
}

func containsType(types []domain.ResourceType, want domain.ResourceType) bool {
	for _, t := range types {
		if t == want {
			return true
		}
	}
	return false
}

func typeList(types []domain.ResourceType) string {
	names := make([]string, 0, len(types))
	for _, t := range types {
		names = append(names, string(t))
	}
	return strings.Join(names, ",")
}

func ParseSelection(line string, findings []Finding) ([]Finding, error) {
	line = strings.ToLower(strings.TrimSpace(line))
	if line == "" {
		return nil, nil
	}
	if line == "all" {
		return append([]Finding(nil), findings...), nil
	}
	picked := map[int]bool{}
	for _, part := range strings.Split(line, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if lo, hi, ok := strings.Cut(part, "-"); ok {
			a, err1 := strconv.Atoi(strings.TrimSpace(lo))
			b, err2 := strconv.Atoi(strings.TrimSpace(hi))
			if err1 != nil || err2 != nil || a < 1 || b > len(findings) || a > b {
				return nil, fmt.Errorf("invalid range %q", part)
			}
			for i := a; i <= b; i++ {
				picked[i] = true
			}
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 || n > len(findings) {
			return nil, fmt.Errorf("invalid selection %q", part)
		}
		picked[n] = true
	}
	var out []Finding
	for i, f := range findings {
		if picked[i+1] {
			out = append(out, f)
		}
	}
	return out, nil
}

// ValidateCategory rejects absolute or escaping category paths.
func ValidateCategory(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("category name is required")
	}
	if filepath.IsAbs(s) {
		return "", fmt.Errorf("category must be relative: %q", raw)
	}
	clean := filepath.ToSlash(filepath.Clean(s))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("invalid category %q", raw)
	}
	return strings.Trim(clean, "/"), nil
}
