package tui

import (
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// Motion works on finished frames: the dashboard always renders its settled
// state and the player decides how to get there. Keys are never delayed.
type effect int

const (
	effectNone  effect = iota
	effectIntro        // the logo source sends its beams across the screen
	effectSlide        // the next screen glides in, from the side it lives on
	effectSweep        // only the cells that changed are repainted, in a wave
	effectPulse        // a glint runs through the idle logo
)

var effectTime = map[effect]time.Duration{
	effectIntro: 650 * time.Millisecond,
	effectSlide: 240 * time.Millisecond,
	effectSweep: 260 * time.Millisecond,
	effectPulse: 1100 * time.Millisecond,
}

const (
	frameTime = 25 * time.Millisecond
	idleTime  = 150 * time.Millisecond
	pulseRest = 4 * time.Second
)

// DetectMotion is off without colour and when BAGENT_NO_MOTION is set.
func DetectMotion(t Theme) bool { return t.Color && os.Getenv("BAGENT_NO_MOTION") == "" }

type cell struct {
	r     rune
	style string
}

type player struct {
	enabled bool
	theme   Theme

	width, height int
	screen        screen
	depth, step   int
	from, to      [][]cell
	lines         []string
	painted       []string

	effect effect
	dir    int
	start  time.Time
	ended  time.Time
}

// show takes the state after a key and picks the effect that explains it.
func (p *player) show(d *Dashboard, key string, width, height int, now time.Time) {
	lines := d.View(p.theme, width, height)
	first := p.lines == nil
	resized := width != p.width || height != p.height
	next, dir := effectNone, 1
	switch {
	case !p.enabled || len(lines) != height:
	case first:
		if d.screen == screenHome {
			next = effectIntro
		}
	case resized:
	case d.screen != p.screen || d.screen == screenProfiles && d.draft.step != p.step:
		next = effectSlide
		if len(d.trail) < p.depth || d.screen == p.screen && d.draft.step < p.step {
			dir = -1
		}
	case d.screen != screenHome && (key == "confirm" || !d.typing() && (key == "toggle" || key == "x" || key == "u")):
		next = effectSweep
	}
	if p.enabled {
		p.from, p.to = p.to, parseCells(lines, width)
	}
	p.lines, p.width, p.height = lines, width, height
	p.screen, p.depth, p.step = d.screen, len(d.trail), d.draft.step
	p.effect, p.dir, p.start, p.ended = next, dir, now, now
	if resized {
		p.painted = nil
	}
}

// next advances the clock. It returns what to write, if anything, and how
// long to wait before asking again.
func (p *player) next(now time.Time) (string, time.Duration) {
	if p.effect == effectNone && p.enabled && p.screen == screenHome && len(p.lines) == p.height && now.Sub(p.ended) >= pulseRest {
		p.effect, p.start = effectPulse, now
	}
	if p.effect == effectNone {
		return "", idleTime
	}
	progress := float64(now.Sub(p.start)) / float64(effectTime[p.effect])
	if progress >= 1 {
		p.effect, p.ended = effectNone, now
		return p.settled(), idleTime
	}
	return p.paint(p.blend(progress)), frameTime
}

const (
	syncStart = "\x1b[?2026h"
	syncEnd   = "\x1b[?2026l"
)

func (p *player) settled() string {
	p.painted = p.lines
	return syncStart + "\x1b[H" + strings.Join(p.lines, "\x1b[K\r\n") + "\x1b[K\x1b[J" + syncEnd
}

// paint writes only the rows that differ from what is on screen.
func (p *player) paint(lines []string) string {
	var b strings.Builder
	for i, l := range lines {
		if i < len(p.painted) && p.painted[i] == l {
			continue
		}
		b.WriteString("\x1b[" + strconv.Itoa(i+1) + ";1H" + l + "\x1b[K")
	}
	p.painted = lines
	if b.Len() == 0 {
		return ""
	}
	return syncStart + b.String() + syncEnd
}

func (p *player) blend(progress float64) []string {
	eased := 1 - math.Pow(1-progress, 3)
	front := eased * float64(p.width+edgeWidth)
	out := make([]string, len(p.to))
	for y, row := range p.to {
		body := y >= 2 && y < p.height-2
		frame := row
		switch {
		case p.effect == effectSweep || p.effect == effectSlide && y == 1:
			frame = sweep(p.from[y], row, front)
		case !body:
		case p.effect == effectSlide:
			shift := int(math.Round((1 - eased) * float64(p.dir*p.width) / 5))
			frame = make([]cell, len(row))
			for x := range frame {
				frame[x] = cell{r: ' '}
				if src := x - shift; src >= 0 && src < len(row) {
					frame[x] = cell{row[src].r, tint(row[src].style, ground, 0.8*(1-eased))}
				}
			}
		case p.effect == effectIntro:
			frame = sweep(make([]cell, len(row)), row, front)
		case p.effect == effectPulse:
			at := progress * float64(p.width+2*edgeWidth)
			frame = append([]cell(nil), row...)
			for x, c := range frame {
				near := 1 - math.Abs(float64(x)+edgeWidth-at)/edgeWidth
				if near > 0 && strings.ContainsRune("█▇▆", c.r) {
					frame[x].style = tint(c.style, white, near*0.8)
				}
			}
		}
		out[y] = renderCells(frame)
	}
	return out
}

const edgeWidth = 8

// sweep reveals the changed cells of a row up to front, brightest at the edge.
func sweep(from, to []cell, front float64) []cell {
	out := append([]cell(nil), to...)
	for x := range out {
		old := from[x]
		if old.r == 0 {
			old.r = ' '
		}
		if old == to[x] {
			continue
		}
		behind := front - float64(x)
		if behind < 0 {
			out[x] = old
		} else if behind < edgeWidth {
			out[x].style = tint(to[x].style, white, 0.7*(1-behind/edgeWidth))
		}
	}
	return out
}

func parseCells(lines []string, width int) [][]cell {
	out := make([][]cell, len(lines))
	for y, l := range lines {
		row := make([]cell, 0, width)
		style := ""
		for l != "" {
			if strings.HasPrefix(l, "\x1b[") {
				if end := strings.IndexByte(l, 'm'); end > 0 {
					if style = l[2:end]; style == "0" {
						style = ""
					}
					l = l[end+1:]
					continue
				}
			}
			for _, r := range l {
				row = append(row, cell{r, style})
				l = l[len(string(r)):]
				break
			}
		}
		for len(row) < width {
			row = append(row, cell{r: ' '})
		}
		out[y] = row[:width]
	}
	return out
}

func renderCells(row []cell) string {
	end := len(row)
	for end > 0 && row[end-1].r == ' ' && !strings.Contains(row[end-1].style, "48;5;") {
		end--
	}
	var b strings.Builder
	style := ""
	for _, c := range row[:end] {
		if c.style != style {
			if style != "" {
				b.WriteString("\x1b[0m")
			}
			if c.style != "" {
				b.WriteString("\x1b[" + c.style + "m")
			}
			style = c.style
		}
		b.WriteRune(c.r)
	}
	if style != "" {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

type rgb [3]float64

var (
	ground = rgb{18, 18, 18}
	white  = rgb{255, 255, 255}
	levels = [6]float64{0, 95, 135, 175, 215, 255}
)

// tint moves the xterm-256 colours of a style towards another colour.
func tint(style string, to rgb, amount float64) string {
	parts := strings.Split(style, ";")
	for i := 0; i+2 < len(parts); i++ {
		if (parts[i] != "38" && parts[i] != "48") || parts[i+1] != "5" {
			continue
		}
		if n, err := strconv.Atoi(parts[i+2]); err == nil && n >= 16 {
			c := paletteRGB(n)
			for j := range c {
				c[j] += (to[j] - c[j]) * amount
			}
			parts[i+2] = strconv.Itoa(nearest(c))
		}
		i += 2
	}
	return strings.Join(parts, ";")
}

func paletteRGB(n int) rgb {
	if n >= 232 {
		v := float64(8 + 10*(n-232))
		return rgb{v, v, v}
	}
	n -= 16
	return rgb{levels[n/36], levels[n/6%6], levels[n%6]}
}

func nearest(c rgb) int {
	best, at := math.Inf(1), 16
	for n := 16; n < 256; n++ {
		p := paletteRGB(n)
		distance := 0.0
		for j := range c {
			distance += (p[j] - c[j]) * (p[j] - c[j])
		}
		if distance < best {
			best, at = distance, n
		}
	}
	return at
}
