package bulk

import (
	"regexp"
	"strings"
)

var modelName = regexp.MustCompile(`(?i)\b(opus|sonnet|haiku|fable|gpt-?[0-9][\w.-]*|o[134](-mini)?|gemini[- ]?[0-9][\w.-]*|claude-[\w.-]+|llama[- ]?[0-9][\w.-]*|mistral[\w.-]*|deepseek[\w.-]*|command-r[\w.-]*)\b`)

var modelAssignment = regexp.MustCompile(`(?i)\(?\s*(with\s+|using\s+)?model[:=]\s*("[^"]*"|'[^']*'|\x60[^\x60]*\x60|[\w./:-]+)`)

var modelPhrase = regexp.MustCompile(`(?i)\b(with|using|on|via)\s+(the\s+)?(model\s+)?["\x60]?(claude|gpt|gemini|opus|sonnet|haiku|fable|o[134]|llama|mistral|deepseek)[\w./ -]*["\x60]?`)

func stripModelLines(text string) (string, int) {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	removed := 0
	for _, line := range lines {
		clean := modelAssignment.ReplaceAllString(line, "")
		clean = modelPhrase.ReplaceAllString(clean, "")
		if modelName.MatchString(clean) {
			removed++
			continue
		}
		if clean != line {
			removed++
		}
		out = append(out, clean)
	}
	return strings.Join(out, "\n"), removed
}
