package meta

import "strings"

// NormalizeID lowercases an identifier and collapses separators into single
// dashes, dropping characters that are not safe in a resource ID.
func NormalizeID(s string) string {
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

// Humanize turns an identifier into a display name. "golang" is rendered as
// the language's conventional name rather than as a title-cased word.
func Humanize(id string) string {
	id = strings.ReplaceAll(id, "golang", "Go")
	words := strings.FieldsFunc(id, func(r rune) bool { return r == '-' || r == '_' })
	for i, w := range words {
		if w == "" {
			continue
		}
		words[i] = strings.ToUpper(w[:1]) + w[1:]
	}
	return strings.Join(words, " ")
}
