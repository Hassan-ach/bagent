package tui

import (
	"os"
	"strconv"
	"strings"
	"unicode"
)

// Colours are xterm-256 indexes, so every terminal renders the same palette.
const (
	colText   = 255
	colMuted  = 247
	colRule   = 237
	colLocked = 242
	colGround = 233
	colAccent = 183
	colAlarm  = 203
)

// Theme decides how the dashboard is painted. Without colour, support levels
// are told apart by ASCII glyphs alone.
type Theme struct{ Color bool }

// DetectTheme honours NO_COLOR (https://no-color.org).
func DetectTheme() Theme { return Theme{Color: os.Getenv("NO_COLOR") == ""} }

func (t Theme) fg(color int, s string) string {
	if !t.Color || s == "" {
		return s
	}
	return "\x1b[38;5;" + strconv.Itoa(color) + "m" + s + "\x1b[0m"
}

func (t Theme) bold(color int, s string) string {
	if !t.Color || s == "" {
		return s
	}
	return "\x1b[1;38;5;" + strconv.Itoa(color) + "m" + s + "\x1b[0m"
}

func (t Theme) block(bg int, s string) string {
	if !t.Color {
		return s
	}
	return "\x1b[1;38;5;" + strconv.Itoa(colGround) + ";48;5;" + strconv.Itoa(bg) + "m" + s + "\x1b[0m"
}

// focus marks the active row; without colour it falls back to a pointer.
func (t Theme) focus(s string) string {
	if t.Color {
		return t.block(colAccent, s)
	}
	if strings.HasPrefix(s, " ") {
		return ">" + s[1:]
	}
	return s
}

// clean drops control characters: catalog text can come from fetched
// repositories and must not be able to drive the terminal.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

func cells(s string) int { return len([]rune(StripANSI(s))) }

// fit truncates plain text to exactly width cells.
func fit(s string, width int) string {
	if width <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) > width {
		if width == 1 {
			return string(r[:1])
		}
		return string(r[:width-1]) + "…"
	}
	return s + strings.Repeat(" ", width-len(r))
}

// pad right-fills styled text to width cells.
func pad(s string, width int) string {
	if n := width - cells(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func spread(left, right string, width int) string {
	return pad(left, width-cells(right)) + right
}

func wrap(s string, width, maxLines int) []string {
	var out []string
	line := ""
	for _, word := range strings.Fields(s) {
		if line != "" && len([]rune(line))+1+len([]rune(word)) > width {
			out = append(out, line)
			line = ""
		}
		if line != "" {
			line += " "
		}
		line += word
	}
	if line != "" {
		out = append(out, line)
	}
	if len(out) > maxLines {
		out = out[:maxLines]
		out[maxLines-1] = strings.TrimRight(fit(out[maxLines-1]+" …", width), " ")
	}
	for i := range out {
		out[i] = strings.TrimRight(fit(out[i], width), " ")
	}
	return out
}
