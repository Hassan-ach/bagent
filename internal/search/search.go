package search

import "strings"

func Match(query string, fields ...string) bool {
	joined := strings.ToLower(strings.Join(fields, " "))
	for _, token := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(joined, token) {
			return false
		}
	}
	return true
}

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
