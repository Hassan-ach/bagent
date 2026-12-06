// Package setup turns a user's choices (languages, engineering strategies)
// into a concrete resource selection. It also defines the always-on baseline
// of general-purpose capabilities and the interactive multi-select prompt.
package setup

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Facets maps selectable names to the catalog resources they pull in.
type Facets struct {
	Languages  map[string][]string `yaml:"languages"`
	Strategies map[string][]string `yaml:"strategies"`
}

// Baseline is the general-purpose resource set included in every project.
type Baseline struct {
	Description string   `yaml:"description"`
	Resources   []string `yaml:"resources"`
}

// Selection is what the user chose.
type Selection struct {
	Languages       []string
	Strategies      []string
	IncludeBaseline bool
}

// LoadFacets reads the first existing path. A missing file is an error.
func LoadFacets(paths ...string) (Facets, error) {
	var f Facets
	path, err := firstExisting(paths)
	if err != nil {
		return f, fmt.Errorf("facets file not found (looked in %s): %w", strings.Join(paths, ", "), err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return f, err
	}
	if err := yaml.Unmarshal(data, &f); err != nil {
		return f, fmt.Errorf("parse facets %s: %w", path, err)
	}
	return f, nil
}

// LoadBaseline reads the first existing path. A missing file yields an empty
// baseline instead of an error, so the baseline is optional.
func LoadBaseline(paths ...string) (Baseline, error) {
	var b Baseline
	path, err := firstExisting(paths)
	if err != nil {
		return b, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return b, err
	}
	if err := yaml.Unmarshal(data, &b); err != nil {
		return b, fmt.Errorf("parse baseline %s: %w", path, err)
	}
	return b, nil
}

func firstExisting(paths []string) (string, error) {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", os.ErrNotExist
}

// LanguageNames returns the selectable language names, sorted.
func (f Facets) LanguageNames() []string { return sortedKeys(f.Languages) }

// StrategyNames returns the selectable strategy names, sorted.
func (f Facets) StrategyNames() []string { return sortedKeys(f.Strategies) }

func sortedKeys(m map[string][]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Plan expands a selection into a deduplicated list of resource IDs.
// Baseline resources come first, then languages, then strategies.
func Plan(f Facets, b Baseline, sel Selection) ([]string, error) {
	var unknown []string
	add := func(kind string, table map[string][]string, names []string, out *[]string) {
		for _, name := range names {
			ids, ok := table[name]
			if !ok {
				unknown = append(unknown, kind+":"+name)
				continue
			}
			*out = append(*out, ids...)
		}
	}
	var out []string
	if sel.IncludeBaseline {
		out = append(out, b.Resources...)
	}
	add("language", f.Languages, sel.Languages, &out)
	add("strategy", f.Strategies, sel.Strategies, &out)
	if len(unknown) > 0 {
		return nil, fmt.Errorf("unknown selection %s", strings.Join(unknown, ", "))
	}
	return dedupe(out), nil
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// Prompt runs a numbered multi-select for languages and strategies, followed
// by a yes/no question for the baseline.
func Prompt(in io.Reader, out io.Writer, f Facets, defaults Selection) (Selection, error) {
	sel := Selection{IncludeBaseline: defaults.IncludeBaseline}
	if !defaults.IncludeBaseline {
		sel.IncludeBaseline = true
	}
	reader := bufio.NewReader(in)
	langs, err := choose(reader, out, "Languages you are working with", f.LanguageNames(), defaults.Languages)
	if err != nil {
		return sel, err
	}
	sel.Languages = langs
	strats, err := choose(reader, out, "Strategies you follow", f.StrategyNames(), defaults.Strategies)
	if err != nil {
		return sel, err
	}
	sel.Strategies = strats
	fmt.Fprintf(out, "Include the general baseline (git, review, security, PR)? [Y/n]: ")
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return sel, err
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "n", "no":
		sel.IncludeBaseline = false
	}
	return sel, nil
}

func choose(reader *bufio.Reader, out io.Writer, title string, options []string, defaults []string) ([]string, error) {
	fmt.Fprintf(out, "%s (multiple allowed):\n", title)
	for i, name := range options {
		mark := " "
		for _, d := range defaults {
			if d == name {
				mark = "x"
			}
		}
		fmt.Fprintf(out, "  [%s] %2d) %s\n", mark, i+1, name)
	}
	fmt.Fprintf(out, "> ")
	line, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return append([]string(nil), defaults...), nil
	}
	seen := map[string]bool{}
	var picked []string
	pick := func(name string) error {
		if !seen[name] {
			seen[name] = true
			picked = append(picked, name)
		}
		return nil
	}
	for _, token := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ' ' }) {
		if n, err := strconv.Atoi(token); err == nil {
			if n < 1 || n > len(options) {
				return nil, fmt.Errorf("invalid choice %q: pick 1-%d", token, len(options))
			}
			if err := pick(options[n-1]); err != nil {
				return nil, err
			}
			continue
		}
		found := false
		for _, name := range options {
			if strings.EqualFold(name, token) {
				if err := pick(name); err != nil {
					return nil, err
				}
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown choice %q", token)
		}
	}
	return picked, nil
}
