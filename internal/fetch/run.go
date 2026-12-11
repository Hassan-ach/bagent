package fetch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RunOptions configures the fetch command orchestration: clone, scan, select,
// choose a destination, and import the selected findings.
type RunOptions struct {
	URL         string
	Ref         string
	Refresh     bool
	CacheDir    string // clone cache override (tests)
	To          string // catalog or project (non-interactive default)
	Yes         bool   // select every finding without prompting
	JSON        bool   // list findings only unless Yes is set
	CatalogDir  string // shared catalog for the catalog destination
	ProjectRoot string // project root for the project destination
	Workspace   bool   // project destination is allowed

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
		// Keep the imported manifests with the project: the install needs
		// them for adapter rendering, and later sync/update/doctor runs need
		// them to keep resolving the resources.
		local := filepath.Join(opts.ProjectRoot, ".agents", "fetched")
		res.InstallCatalog = local
		importOpts.CatalogDir = local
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

// ParseSelection parses "1,3-5" or "all" into findings.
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
