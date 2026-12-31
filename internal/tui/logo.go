package tui

import "strings"

// The logo is one solid B, the canonical source, sending out five beams, one
// per harness, that spell the rest of the name.
var (
	logoSource = [5]string{"########.", "###...###", "########.", "###...###", "########."}
	logoBeams  = [5]string{
		"....###...." + "..." + ".#########" + "..." + "#########" + "..." + "####....###" + "..." + "###########",
		"...#####..." + "..." + "###......." + "..." + "###......" + "..." + "#####...###" + "..." + "....###....",
		"..###.###.." + "..." + "###..#####" + "..." + "#######.." + "..." + "###.###.###" + "..." + "....###....",
		".#########." + "..." + "###....###" + "..." + "###......" + "..." + "###...#####" + "..." + "....###....",
		"###.....###" + "..." + ".#########" + "..." + "#########" + "..." + "###....####" + "..." + "....###....",
	}
	logoColors = [5]int{225, 183, 177, 141, 98}
)

const (
	logoWidth = 79
	logoTail  = 4
)

// Logo draws the wordmark in 5 rows, or 10 when tall.
func Logo(t Theme, tall bool) []string {
	var out []string
	for i := range logoBeams {
		source := strings.NewReplacer("#", "█", ".", " ").Replace(logoSource[i])
		beam := "." + logoBeams[i] + strings.Repeat(".", logoTail)
		row := func(lit, thread string) string {
			if !t.Color {
				lit, thread = "#", "-"
				source = strings.ReplaceAll(logoSource[i], ".", " ")
			}
			var b strings.Builder
			b.WriteString(t.fg(colText, source) + " ")
			for rest := beam; rest != ""; {
				n := len(rest) - len(strings.TrimLeft(rest, rest[:1]))
				glyph := thread
				if rest[0] == '#' {
					glyph = lit
				}
				b.WriteString(t.fg(logoColors[i], strings.Repeat(glyph, n)))
				rest = rest[n:]
			}
			return b.String()
		}
		if tall && t.Color {
			out = append(out, row("▆", "▁"), row("█", " "))
			continue
		}
		out = append(out, row("▇", "─"))
	}
	return out
}

// Mark is the one-line logo used in screen headers.
func Mark(t Theme) string {
	if !t.Color {
		return "bagent"
	}
	var b strings.Builder
	b.WriteString(t.block(colText, " B "))
	for _, c := range logoColors {
		b.WriteString(t.fg(c, "█"))
	}
	return b.String() + " " + t.bold(colText, "bagent")
}
