// Package meta holds the shared parsing rules for resource metadata:
// Markdown frontmatter and identifier normalization.
package meta

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// ErrUnterminated reports a frontmatter opener without a closing delimiter.
var ErrUnterminated = errors.New("unterminated frontmatter")

// split is the single frontmatter parser. It always returns the body it could
// determine and, on failure, the raw frontmatter text so lenient callers can
// fall back to a line-based parse.
func split(data []byte) (map[string]interface{}, string, string, error) {
	text := string(data)
	if !strings.HasPrefix(text, "---\n") {
		return map[string]interface{}{}, text, "", nil
	}
	rest := text[len("---\n"):]
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return map[string]interface{}{}, text, "", ErrUnterminated
	}
	fm := rest[:idx]
	body := strings.TrimLeft(rest[idx+len("\n---"):], "\n")
	var fields map[string]interface{}
	if err := yaml.Unmarshal([]byte(fm), &fields); err != nil {
		return nil, body, fm, fmt.Errorf("parse frontmatter: %w", err)
	}
	if fields == nil {
		fields = map[string]interface{}{}
	}
	return fields, body, fm, nil
}

// Split separates a leading YAML frontmatter block from a Markdown body.
// A document without frontmatter is returned unchanged with an empty map.
// Unterminated frontmatter and invalid YAML are reported as errors.
func Split(data []byte) (map[string]interface{}, string, error) {
	fields, body, _, err := split(data)
	if err != nil {
		return nil, "", err
	}
	return fields, body, nil
}

// SplitLenient is Split for importers that must never fail on imperfect
// third-party files: invalid YAML falls back to a line-based parser and
// unterminated frontmatter is treated as body text.
func SplitLenient(data []byte) (map[string]interface{}, string) {
	fields, body, fm, err := split(data)
	if err == nil {
		return fields, body
	}
	if errors.Is(err, ErrUnterminated) {
		return map[string]interface{}{}, string(data)
	}
	return Fallback(fm), body
}

// Fallback parses simple `key: value` frontmatter when YAML fails.
func Fallback(fm string) map[string]interface{} {
	fields := map[string]interface{}{}
	key := ""
	for _, line := range strings.Split(fm, "\n") {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if key != "" {
				fields[key] = strings.TrimSpace(fmt.Sprint(fields[key]) + " " + strings.TrimSpace(line))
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
		fields[key] = v
	}
	return fields
}

// Name returns the frontmatter name field when it is a string.
func Name(data []byte) string {
	fields, _ := SplitLenient(data)
	s, _ := fields["name"].(string)
	return strings.TrimSpace(s)
}
