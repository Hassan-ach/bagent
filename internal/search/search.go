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
