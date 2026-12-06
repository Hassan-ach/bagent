// Package semver implements the small subset of semantic versioning and
// range constraints needed by bagent manifests. It intentionally has no
// external dependencies.
package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a semantic version with an optional pre-release suffix.
type Version struct {
	Major, Minor, Patch int
	Pre                 string
}

// Parse parses a strict semantic version (major.minor.patch[-pre]).
func Parse(s string) (Version, error) {
	var v Version
	if s == "" {
		return v, fmt.Errorf("empty version")
	}
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return v, fmt.Errorf("invalid version %q: want major.minor.patch", s)
	}
	nums := [3]*int{&v.Major, &v.Minor, &v.Patch}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, fmt.Errorf("invalid version %q: bad component %q", s, p)
		}
		*nums[i] = n
	}
	if hasPre {
		if pre == "" {
			return v, fmt.Errorf("invalid version %q: empty pre-release", s)
		}
		v.Pre = pre
	}
	return v, nil
}

// Valid reports whether s is a strict semantic version.
func Valid(s string) bool {
	_, err := Parse(s)
	return err == nil
}

// Compare returns -1, 0 or 1 when a is less than, equal to, or greater than b.
func Compare(a, b string) int {
	av, err := Parse(a)
	if err != nil {
		return -1
	}
	bv, err := Parse(b)
	if err != nil {
		return 1
	}
	if c := cmpInt(av.Major, bv.Major); c != 0 {
		return c
	}
	if c := cmpInt(av.Minor, bv.Minor); c != 0 {
		return c
	}
	if c := cmpInt(av.Patch, bv.Patch); c != 0 {
		return c
	}
	switch {
	case av.Pre == "" && bv.Pre == "":
		return 0
	case av.Pre == "":
		return 1
	case bv.Pre == "":
		return -1
	default:
		return strings.Compare(av.Pre, bv.Pre)
	}
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Matches reports whether version satisfies a space-separated constraint such
// as ">=1.0.0 <2.0.0". An empty constraint matches any valid version.
func Matches(version, constraint string) (bool, error) {
	if !Valid(version) {
		return false, fmt.Errorf("invalid version %q", version)
	}
	fields := strings.Fields(constraint)
	for _, term := range fields {
		op, raw := "=", term
		for _, candidate := range []string{">=", "<=", ">", "<", "="} {
			if strings.HasPrefix(term, candidate) {
				op, raw = candidate, strings.TrimPrefix(term, candidate)
				break
			}
		}
		if !Valid(raw) {
			return false, fmt.Errorf("invalid constraint term %q", term)
		}
		c := Compare(version, raw)
		var ok bool
		switch op {
		case ">=":
			ok = c >= 0
		case "<=":
			ok = c <= 0
		case ">":
			ok = c > 0
		case "<":
			ok = c < 0
		default:
			ok = c == 0
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}
