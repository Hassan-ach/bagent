// Package search provides the one matching rule used by every searchable
// surface of the CLI, so filtering behaves the same everywhere.
package search

import "strings"

// Match reports whether every whitespace-separated token of query occurs
// (case-insensitively) in at least one field. An empty query matches.
func Match(query string, fields ...string) bool {
	joined := strings.ToLower(strings.Join(fields, " "))
	for _, token := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(joined, token) {
			return false
		}
	}
	return true
}

// Score ranks a match: exact id equality first, then prefix, then substring of
// each token. It is only meaningful when Match is true.
func Score(query string, fields ...string) int {
	joined := strings.ToLower(strings.Join(fields, " "))
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return 0
	}
	score := 0
	for _, token := range strings.Fields(q) {
		switch {
		case strings.HasPrefix(joined, token):
			score += 3
		case strings.Contains(joined, " "+token):
			score += 2
		default:
			score++
		}
	}
	if q == strings.ToLower(strings.TrimSpace(fields[0])) {
		score += 5
	}
	return score
}

// FilterStrings keeps the items matching query against themselves.
func FilterStrings(items []string, query string) []string {
	if query == "" {
		return append([]string(nil), items...)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if Match(query, item) {
			out = append(out, item)
		}
	}
	return out
}
