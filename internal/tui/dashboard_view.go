package tui

import (
	"fmt"
	"strings"
)

const (
	minWidth  = 60
	minHeight = 18
	listWidth = 24
)

var (
	screenNames   = [screenCount]string{"Home", "Compose", "Catalog", "Plan", "Doctor"}
	harnessColors = []int{221, 209, 115, 111, 212}
	harnessShades = []int{178, 173, 72, 68, 175}
)

// Frame is a full repaint: it overwrites in place instead of clearing first,
// which avoids flicker.
func (d *Dashboard) Frame(t Theme, width, height int) string {
	lines := d.View(t, width, height)
	return "\x1b[H" + strings.Join(lines, "\x1b[K\r\n") + "\x1b[K\x1b[J"
}

// View renders at most height lines of at most width cells.
func (d *Dashboard) View(t Theme, width, height int) []string {
	if width < minWidth || height < minHeight {
		msg := fmt.Sprintf("bagent needs %d x %d cells, this terminal has %d x %d", minWidth, minHeight, width, height)
		return []string{strings.TrimRight(fit(msg, width), " ")}
	}
	inner := width - 2
	bodyHeight := height - 4
	var body []string
	var keys [][2]string
	switch d.screen {
	case screenHome:
		body, keys = d.viewHome(t, inner, bodyHeight)
	case screenCompose:
		body, keys = d.viewCompose(t, inner, bodyHeight)
	case screenCatalog:
		body, keys = d.viewCatalog(t, inner, bodyHeight)
	case screenPlan:
		body, keys = d.viewPlan(t, inner, bodyHeight)
	case screenDoctor:
		body, keys = d.viewDoctor(t, inner, bodyHeight)
	}
	if d.choosing {
		keys = [][2]string{{"left/right", "choose a screen"}, {"enter", "open it"}, {"esc", "stay here"}}
	}
	lines := []string{d.header(t, inner), ""}
	if len(body) > bodyHeight {
		body = body[:bodyHeight]
	}
	lines = append(lines, body...)
	for len(lines) < height-2 {
		lines = append(lines, "")
	}
	rule := "─"
	if !t.Color {
		rule = "-"
	}
	lines = append(lines, t.fg(colRule, strings.Repeat(rule, inner)), footer(t, keys, inner))
	for i := range lines {
		if lines[i] != "" {
			lines[i] = " " + lines[i]
		}
	}
	return lines
}

func (d *Dashboard) header(t Theme, width int) string {
	var tabs strings.Builder
	for s := screenCompose; s < screenCount; s++ {
		label := fmt.Sprintf(" %d %s ", s, screenNames[s])
		if width < 78 {
			label = fmt.Sprintf(" %d ", s)
		}
		active := d.screen
		if d.choosing {
			active = d.target
		}
		switch {
		case s != active:
			tabs.WriteString(t.fg(colMuted, label))
		case t.Color:
			tabs.WriteString(t.block(colAccent, label))
		default:
			tabs.WriteString("[" + strings.TrimSpace(label) + "]")
		}
	}
	mark := Mark(t)
	room := max(1, width-cells(mark)-cells(tabs.String())-4)
	name := strings.TrimRight(fit(clean(d.data.Project), room), " ")
	return spread(mark+"  "+t.fg(colMuted, name), tabs.String(), width)
}

func footer(t Theme, keys [][2]string, width int) string {
	line := ""
	for _, k := range keys {
		next := t.bold(colText, k[0]) + " " + t.fg(colMuted, k[1])
		if line != "" {
			next = line + "   " + next
		}
		if cells(next) > width {
			break
		}
		line = next
	}
	return line
}

func (d *Dashboard) viewHome(t Theme, width, height int) ([]string, [][2]string) {
	var out []string
	center := func(s string) string {
		return strings.Repeat(" ", max(0, (width-cells(s))/2)) + s
	}
	if width >= logoWidth {
		logo := Logo(t, height >= 28)
		for i := 0; i < clamp((height-len(logo)-10)/2, 0, 4); i++ {
			out = append(out, "")
		}
		for _, l := range logo {
			out = append(out, center(l))
		}
	} else {
		out = append(out, center(t.bold(colAccent, "B A G E N T")))
	}
	installed := 0
	for _, r := range d.data.Resources {
		if r.Installed {
			installed++
		}
	}
	setup := "Set up this project"
	state := "Languages, strategies, harnesses"
	if d.data.Initialized {
		setup, state = "Add to this project", fmt.Sprintf("%d installed", installed)
	}
	pending := "Nothing selected yet"
	if n := len(d.NewIDs()); n > 0 {
		pending = fmt.Sprintf("%d ready to add", n)
	}
	out = append(out, "", center(t.fg(colText, "Universal Agent Toolkit")), "")
	menu := [][2]string{
		{setup, state},
		{"Browse the catalog", fmt.Sprintf("%d resources", len(d.data.Resources))},
		{"Review the plan", pending},
		{"Check for drift", "Compare files with the lockfile"},
	}
	for i, m := range menu {
		row := fmt.Sprintf("  %d  %s  %s", i+1, fit(m[0], 20), fit(m[1], 32))
		if i == d.menu {
			row = t.focus(row)
		} else {
			row = t.fg(colText, row[:27]) + t.fg(colMuted, row[27:])
		}
		out = append(out, center(row))
	}
	if d.data.Note != "" {
		out = append(out, "", center(t.fg(colAlarm, strings.TrimRight(fit(clean(d.data.Note), width), " "))))
	}
	return out, [][2]string{{"arrows", "move"}, {"enter", "open"}, {"q", "quit"}}
}

func (d *Dashboard) viewCompose(t Theme, width, height int) ([]string, [][2]string) {
	right := d.spectrum(t, width-listWidth-3, height)
	left := d.choiceList(t, height)
	n := max(len(left), len(right))
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out = append(out, strings.TrimRight(pad(l, listWidth+3)+r, " "))
	}
	return out, [][2]string{{"space", "toggle"}, {"n/p", "resource"}, {"enter", "plan"}, {"left", "back"}, {"tab", "screens"}, {"x", "drop"}, {"u", "undo"}}
}

func (d *Dashboard) choiceList(t Theme, height int) []string {
	var lines []string
	at, group := 0, ""
	for i, c := range d.choices {
		if c.group != group {
			if group != "" && height >= 30 {
				lines = append(lines, "")
			}
			group = c.group
			lines = append(lines, t.fg(colMuted, group))
		}
		box := "[ ]"
		if c.locked {
			box = "[=]"
		} else if c.on {
			box = "[x]"
		}
		row := fit(" "+box+" "+clean(c.name), listWidth)
		switch {
		case i == d.cursor:
			at = len(lines)
			row = t.focus(row)
		case c.on:
			row = t.bold(colText, row)
		default:
			row = t.fg(colMuted, row)
		}
		lines = append(lines, row)
	}
	start := clamp(at-height/2, 0, max(0, len(lines)-height))
	shown := append([]string(nil), lines[start:min(len(lines), start+height)]...)
	if start > 0 {
		shown[0] = t.fg(colMuted, " more above")
	}
	if start+height < len(lines) {
		shown[len(shown)-1] = t.fg(colMuted, " more below")
	}
	return shown
}

// spectrum draws one lane per harness with one cell per resource, so gaps in
// a harness line up with the canonical lane above.
func (d *Dashboard) spectrum(t Theme, width, height int) []string {
	set := d.set()
	all := flatten(set)
	lanes := d.harnesses()
	out := []string{t.bold(colText, strings.TrimRight(fit(d.headline(len(all), lanes), width), " "))}
	for _, l := range wrap(d.gaps(set, lanes), width, 2) {
		out = append(out, t.fg(colMuted, l))
	}
	if len(all) == 0 {
		return out
	}
	focus := all[indexOf(all, d.focusID)]
	res := d.byID[focus]

	const label, count = 11, 5
	bar := func(paint func(typ string, i int, focused bool) string) string {
		return paintGroups(set, width-label-count, focus, paint)
	}
	tall := height >= 11+4*len(lanes)
	var heads strings.Builder
	paintHeads(&heads, set, width-label-count)
	out = append(out, strings.Repeat(" ", label)+t.fg(colMuted, strings.TrimRight(heads.String(), " ")))
	canonical := bar(func(_ string, i int, focused bool) string {
		if !t.Color {
			return pick(focused, "@", "#")
		}
		if focused {
			return t.fg(colAlarm, "█")
		}
		return t.fg(pickInt(i%2 == 0, 255, 250), "█")
	})
	line := t.bold(colText, fit("canonical", label)) + canonical
	out = append(out, spread(line, t.bold(colText, fmt.Sprint(len(all))), width))
	if tall {
		out = append(out, strings.Repeat(" ", label)+canonical)
	}
	dir := ".agents/" + res.Type + "s/" + focus + "/"
	out = append(out, strings.Repeat(" ", label)+t.bold(colText, strings.TrimRight(fit(dir, width-label), " ")), "")

	for _, h := range lanes {
		color, shade := d.hue(h.Name)
		reach := 0
		for _, id := range all {
			if h.Support[d.byID[id].Type] != SupportNone {
				reach++
			}
		}
		lane := bar(func(typ string, i int, focused bool) string {
			return supportCell(t, h.Support[typ], pickInt(i%2 == 0, color, shade), focused)
		})
		out = append(out, spread(t.bold(color, fit(clean(h.Name), label))+lane, t.bold(color, fmt.Sprint(reach)), width))
		if tall {
			out = append(out, strings.Repeat(" ", label)+lane)
		}
		out = append(out, strings.Repeat(" ", label)+t.fg(colMuted, strings.TrimRight(fit(target(h, res), width-label), " ")))
		if tall {
			out = append(out, "")
		}
	}
	return out
}

func (d *Dashboard) headline(n int, lanes []Harness) string {
	noun := "harnesses"
	if len(lanes) == 1 {
		noun = "harness"
	}
	return fmt.Sprintf("%s from one source, %d %s", plural(n, "resource"), len(lanes), noun)
}

// gaps names the harnesses that will not receive every resource.
func (d *Dashboard) gaps(set map[string][]string, lanes []Harness) string {
	if len(lanes) == 0 {
		return "Pick at least one harness."
	}
	var parts []string
	for _, h := range lanes {
		missed := 0
		var types []string
		for _, typ := range typeOrder {
			if n := len(set[typ]); n > 0 && h.Support[typ] == SupportNone {
				missed += n
				types = append(types, typ+"s")
			}
		}
		if missed > 0 {
			parts = append(parts, fmt.Sprintf("%s skips %d (%s)", clean(h.Name), missed, strings.Join(types, ", ")))
		}
	}
	if len(parts) == 0 {
		return "Every selected harness receives the full set."
	}
	return strings.Join(parts, ". ") + "."
}

func (d *Dashboard) hue(name string) (int, int) {
	for i, h := range d.data.Harnesses {
		if h.Name == name {
			return harnessColors[i%len(harnessColors)], harnessShades[i%len(harnessShades)]
		}
	}
	return colText, colMuted
}

func target(h Harness, r Resource) string {
	s := h.Support[r.Type]
	if s == SupportNone {
		return "no " + r.Type + " form, not rendered"
	}
	path := ""
	if h.Target != nil {
		path = clean(h.Target(r.Type, r.ID))
	}
	if s == SupportDegraded {
		path += " (degraded)"
	}
	return path
}

func supportCell(t Theme, s Support, color int, focused bool) string {
	glyph, ascii := "·", "."
	switch s {
	case SupportNative:
		glyph, ascii = "█", "#"
	case SupportDegraded:
		glyph, ascii = "▒", "~"
	default:
		color = 240
	}
	if !t.Color {
		return pick(focused && s != SupportNone, "@", ascii)
	}
	if focused && s != SupportNone {
		color = colText
	}
	return t.fg(color, glyph)
}

// scale returns how many cells one resource takes and, once they no longer
// fit, how many resources share a cell.
func scale(set map[string][]string, width int) (perItem, perCell int) {
	n, groups := 0, 0
	for _, ids := range set {
		if len(ids) > 0 {
			groups++
			n += len(ids)
		}
	}
	room := max(1, width-(groups-1))
	if n == 0 {
		return 1, 1
	}
	if n <= room {
		return min(3, room/n), 1
	}
	for perCell = 2; ; perCell++ {
		used := 0
		for _, ids := range set {
			used += (len(ids) + perCell - 1) / perCell
		}
		if used <= room || perCell >= n {
			return 1, perCell
		}
	}
}

func paintGroups(set map[string][]string, width int, focus string, paint func(typ string, i int, focused bool) string) string {
	perItem, perCell := scale(set, width)
	var groups []string
	for _, typ := range typeOrder {
		ids := set[typ]
		if len(ids) == 0 {
			continue
		}
		var b strings.Builder
		for i := 0; i*perCell < len(ids); i++ {
			chunk := ids[i*perCell : min(len(ids), (i+1)*perCell)]
			b.WriteString(strings.Repeat(paint(typ, i, containsStr(chunk, focus)), perItem))
		}
		groups = append(groups, b.String())
	}
	return strings.Join(groups, " ")
}

func paintHeads(b *strings.Builder, set map[string][]string, width int) {
	perItem, perCell := scale(set, width)
	for _, typ := range typeOrder {
		n := len(set[typ])
		if n == 0 {
			continue
		}
		room := (n + perCell - 1) / perCell * perItem
		label := fmt.Sprintf("%s %d", typ, n)
		if len(label) > room {
			label = typ
		}
		if len(label) > room {
			label = typ[:1]
		}
		b.WriteString(fit(label, room) + " ")
	}
}

func (d *Dashboard) viewCatalog(t Theme, width, height int) ([]string, [][2]string) {
	caret := "█"
	if !t.Color {
		caret = "_"
	}
	marks := ""
	if n := len(d.marked); n > 0 {
		marks = fmt.Sprintf("%d marked", n)
	}
	count := fmt.Sprintf("%d of %d resources", len(d.found), len(d.data.Resources))
	out := []string{
		spread(t.bold(colText, count), t.bold(colAccent, marks), width),
		t.fg(colAccent, "/ ") + t.bold(colText, strings.TrimLeft(d.query, " ")) + t.fg(colAccent, caret),
		"",
	}
	keys := [][2]string{{"type", "search"}, {"up/down", "move"}, {"enter", "mark"}, {"left", "back"}, {"esc", "clear"}, {"tab", "screens"}}
	if len(d.found) == 0 {
		return append(out, t.fg(colMuted, "No match. Try fewer words.")), keys
	}
	rows := height - len(out)
	d.page = max(1, rows)
	left := width
	if width >= 100 {
		left = width * 11 / 20
	}
	var list []string
	start := clamp(d.row-rows/2, 0, max(0, len(d.found)-rows))
	for i := start; i < min(len(d.found), start+rows); i++ {
		r := d.byID[d.found[i]]
		mark := " "
		if r.Installed {
			mark = "="
		} else if d.marked[r.ID] {
			mark = "+"
		}
		idWidth := max(16, left-7-11-20-len(d.data.Harnesses))
		plain := fmt.Sprintf(" %s %s %s %s ", mark, fit(clean(r.ID), idWidth), fit(r.Type, 10), fit(r.Category, 18))
		if i == d.row {
			plain = t.focus(plain)
		} else {
			cut := len([]rune(" x ")) + idWidth
			runes := []rune(plain)
			plain = t.fg(colText, string(runes[:cut])) + t.fg(colMuted, string(runes[cut:]))
		}
		for _, h := range d.data.Harnesses {
			color, _ := d.hue(h.Name)
			plain += supportCell(t, h.Support[r.Type], color, false)
		}
		list = append(list, plain)
	}
	if width < 100 {
		return append(out, list...), keys
	}
	detail := d.detail(t, d.byID[d.found[d.row]], width-left-3)
	for i := 0; i < max(len(list), len(detail)); i++ {
		l, r := "", ""
		if i < len(list) {
			l = list[i]
		}
		if i < len(detail) {
			r = detail[i]
		}
		out = append(out, strings.TrimRight(pad(l, left+3)+r, " "))
	}
	return out, keys
}

func (d *Dashboard) detail(t Theme, r Resource, width int) []string {
	state := "not installed"
	if r.Installed {
		state = "installed"
	} else if d.marked[r.ID] {
		state = "marked"
	}
	out := []string{
		t.bold(colText, strings.TrimRight(fit(clean(r.ID), width), " ")),
		t.fg(colMuted, strings.TrimRight(fit(r.Type+", "+r.Category+", "+clean(r.Version)+", "+state, width), " ")),
		"",
	}
	for _, l := range wrap(r.Description, width, 6) {
		out = append(out, t.fg(colText, l))
	}
	out = append(out, "")
	for _, h := range d.data.Harnesses {
		color, _ := d.hue(h.Name)
		out = append(out,
			t.bold(color, fit(clean(h.Name), 11))+strings.Repeat(supportCell(t, h.Support[r.Type], color, false), max(1, width-11)),
			strings.Repeat(" ", 11)+t.fg(colMuted, strings.TrimRight(fit(target(h, r), width-11), " ")))
	}
	return out
}

func (d *Dashboard) viewPlan(t Theme, width, height int) ([]string, [][2]string) {
	keys := [][2]string{{"left", "back"}, {"up/down", "scroll"}, {"tab", "screens"}}
	reason := d.blocked()
	if reason != "" {
		out := []string{t.bold(colText, "Nothing to write")}
		if d.planErr != nil {
			out[0] = t.bold(colAlarm, "This plan cannot be applied")
		}
		for _, l := range wrap(reason, width, 4) {
			out = append(out, t.fg(colMuted, l))
		}
		return out, keys
	}
	keys = append([][2]string{{"enter", "write files"}}, keys...)
	title := "Apply " + plural(len(d.plan), "resource change") + " to this project?"
	if len(d.plan) == 0 {
		title = "Render installed resources for " + strings.Join(d.on(groupHarnesses, true), ", ") + "?"
	}
	out := []string{
		t.bold(colText, strings.TrimRight(fit(clean(title), width), " ")),
		t.fg(colMuted, strings.TrimRight(fit("Nothing is written yet. Conflict policy for edited files: "+clean(d.data.Conflict)+".", width), " ")),
		t.fg(colMuted, "Harnesses: ") + t.fg(colText, strings.TrimRight(fit(clean(strings.Join(d.on(groupHarnesses, false), ", ")), width-11), " ")),
		"",
	}
	cols := clamp(width/38, 1, 3)
	colWidth := width / cols
	rows := max(1, height-len(out)-1)
	d.page = rows
	start := clamp(d.scroll, 0, max(0, (len(d.plan)+cols-1)/cols-rows))
	d.scroll = start
	perCol := max(rows+start, (len(d.plan)+cols-1)/cols)
	for r := start; r < min(perCol, start+rows); r++ {
		line := ""
		for c := 0; c < cols; c++ {
			i := c*perCol + r
			if i >= len(d.plan) {
				continue
			}
			p := d.plan[i]
			sign := map[string]string{"add": "+", "upgrade": "^", "downgrade": "v", "remove": "-"}[p.Kind]
			name := fit(clean(p.ID), colWidth-13)
			line += t.bold(colAccent, fit(sign, 2)) + t.fg(colText, name) + " " + t.fg(colMuted, fit(d.byID[p.ID].Type, 10))
		}
		if line != "" {
			out = append(out, strings.TrimRight(line, " "))
		}
	}
	return out, keys
}

func (d *Dashboard) viewDoctor(t Theme, width, height int) ([]string, [][2]string) {
	keys := [][2]string{{"left", "back"}, {"r", "check again"}, {"tab", "screens"}}
	switch {
	case !d.data.Initialized:
		return []string{t.bold(colText, "This project is not set up yet"), t.fg(colMuted, "Open Compose to choose resources and harnesses.")}, keys
	case d.issErr != nil:
		out := []string{t.bold(colAlarm, "The check could not run")}
		for _, l := range wrap(clean(d.issErr.Error()), width, 4) {
			out = append(out, t.fg(colMuted, l))
		}
		return out, keys
	case len(d.issues) == 0:
		return []string{t.bold(colText, "No drift"), t.fg(colMuted, "Every managed file matches the lockfile.")}, keys
	}
	keys = append([][2]string{{"enter", "run sync"}, {"up/down", "scroll"}}, keys...)
	out := []string{
		t.bold(colText, plural(len(d.issues), "problem")+" found"),
		t.fg(colMuted, strings.TrimRight(fit("Sync restores missing files. Conflict policy for edited files: "+clean(d.data.Conflict)+".", width), " ")),
		t.fg(colMuted, strings.TrimRight(fit("Change that with conflict_policy in .agents/config.yaml.", width), " ")),
		"",
	}
	rows := max(1, (height-len(out))/3)
	d.page = rows
	start := clamp(d.scroll, 0, max(0, len(d.issues)-rows))
	d.scroll = start
	for _, p := range d.issues[start:min(len(d.issues), start+rows)] {
		out = append(out,
			t.bold(colAlarm, fit(clean(p.Kind), 18))+t.bold(colText, strings.TrimRight(fit(clean(p.ID), width-18), " ")),
			strings.Repeat(" ", 18)+t.fg(colMuted, strings.TrimRight(fit(clean(strings.TrimSpace(p.Path+"  "+p.Message)), width-18), " ")),
			"")
	}
	return out, keys
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func pickInt(cond bool, a, b int) int {
	if cond {
		return a
	}
	return b
}
