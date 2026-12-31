package tui

import (
	"fmt"
	"slices"
	"strings"
)

const (
	minWidth  = 60
	minHeight = 18
	listWidth = 24
)

var (
	screenNames   = [screenCount]string{"Home", "Harness", "Compose", "Catalog", "Plan", "Doctor", "Profiles"}
	harnessColors = []int{221, 209, 115, 111, 212}
	harnessShades = []int{178, 173, 72, 68, 175}
)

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
	case screenHarness:
		body, keys = d.viewHarness(t, inner, bodyHeight)
	case screenCompose:
		body, keys = d.viewCompose(t, inner, bodyHeight)
	case screenCatalog:
		body, keys = d.viewFinder(t, &d.finder, inner, bodyHeight)
	case screenPlan:
		body, keys = d.viewPlan(t, inner, bodyHeight)
	case screenDoctor:
		body, keys = d.viewDoctor(t, inner, bodyHeight)
	case screenProfiles:
		body, keys = d.viewProfiles(t, inner, bodyHeight)
	}
	if d.choosing {
		keys = [][2]string{{"left/right", "choose a screen"}, {"enter", "open it"}, {"esc", "stay here"}}
	}
	lines := []string{d.header(t, inner), d.progress(t, inner)}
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
	for s := screenHarness; s < screenCount; s++ {
		label := fmt.Sprintf(" %d %s ", s, screenNames[s])
		active := d.screen
		if d.choosing {
			active = d.target
		}
		// Narrow terminals only have room for the name of the active one.
		if width < 92 && s != active {
			label = fmt.Sprintf(" %d ", s)
		}
		switch {
		case s != active && d.needsHarness(s):
			tabs.WriteString(t.fg(colLocked, label))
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

// progress shows how far the setup is: harness, resources, plan.
func (d *Dashboard) progress(t Theme, width int) string {
	step := map[screen]int{screenHarness: 1, screenCompose: 2, screenPlan: 3}[d.screen]
	if d.screen == screenProfiles {
		step = d.draft.step
	}
	if step == 0 || !t.Color {
		return ""
	}
	done := width * step / 3
	return t.fg(colAccent, strings.Repeat("━", done)) + t.fg(colRule, strings.Repeat("━", width-done))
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
	setup := "Choose resources"
	state := "Languages, strategies, baseline"
	if d.data.Initialized {
		setup, state = "Add resources", fmt.Sprintf("%d installed", installed)
	}
	pending := "Nothing selected yet"
	if n := len(d.NewIDs()); n > 0 {
		pending = fmt.Sprintf("%d ready to add", n)
	}
	out = append(out, "", center(t.fg(colText, "Universal Agent Toolkit")))
	if height >= 16 {
		out = append(out, "")
	}
	chosen := strings.Join(d.on(groupHarnesses, false), ", ")
	if chosen == "" {
		chosen = "Start here"
	}
	menu := [][2]string{
		{"Choose harnesses", clean(chosen)},
		{setup, state},
		{"Browse the catalog", fmt.Sprintf("%d resources", len(d.data.Resources))},
		{"Review the plan", pending},
		{"Check for drift", "Compare files with the lockfile"},
		{"Create a profile", plural(len(d.data.Profiles), "profile") + " to build on"},
	}
	for i, m := range menu {
		locked := d.needsHarness(screen(i + 1))
		if locked {
			m[1] = "After the harness"
		}
		row := fmt.Sprintf("  %d  %s  %s", i+1, fit(m[0], 20), fit(m[1], 32))
		if i == d.menu {
			row = t.focus(row)
		} else if locked {
			row = t.fg(colLocked, row)
		} else {
			row = t.fg(colText, row[:27]) + t.fg(colMuted, row[27:])
		}
		out = append(out, center(row))
	}
	if d.data.Note != "" {
		if len(out)+2 <= height {
			out = append(out, "")
		}
		out = append(out, center(t.fg(colAlarm, strings.TrimRight(fit(clean(d.data.Note), width), " "))))
	}
	return out, [][2]string{{"arrows", "move"}, {"enter", "open"}, {"q", "quit"}}
}

// viewHarness shows one card per harness: its colour, what it accepts, and
// where a skill would land.
func (d *Dashboard) viewHarness(t Theme, width, height int) ([]string, [][2]string) {
	hint := "Pick one or more. Resources come next."
	if n := len(d.data.Harnesses); n > 0 && d.missing() == n {
		hint = "None was found on this computer. You can still prepare a project for one."
	}
	color := colMuted
	if d.notice != "" {
		hint, color = d.notice, colAccent
	}
	out := []string{
		t.bold(colText, strings.TrimRight(fit("Which harnesses do you use?", width), " ")),
		t.fg(color, strings.TrimRight(fit(hint, width), " ")),
	}
	shown, hidden := d.shown(), d.hidden()
	if hidden > 0 {
		height--
	}
	size := clamp((height-len(out))/max(1, len(shown)), 2, 4)
	cells := clamp((width-21)/len(typeOrder)-1, 2, 10)
	if height >= len(out)+1+size*len(shown) {
		heads := ""
		for _, typ := range typeOrder {
			heads += fit(typ, cells) + " "
		}
		out = append(out, strings.Repeat(" ", 21)+t.fg(colMuted, strings.TrimRight(heads, " ")))
	}
	rows := max(1, (height-len(out))/size)
	start := clamp(d.harness-rows/2, 0, max(0, len(shown)-rows))
	for row := start; row < min(len(shown), start+rows); row++ {
		out = append(out, d.harnessCard(t, shown[row], row == d.harness, width, size, cells)...)
	}
	if hidden > 0 {
		more := fmt.Sprintf(" + %d not installed on this computer ", hidden)
		if d.harness == len(shown) {
			more = t.focus(more)
		} else {
			more = t.fg(colMuted, more)
		}
		out = append(out, more)
	}
	return out, [][2]string{{"up/down", "move"}, {"space", "choose"}, {"right", "next"}, {"left", "back"}, {"tab", "screens"}}
}

// harnessCard draws one harness on size lines; cells is the width of a type.
func (d *Dashboard) harnessCard(t Theme, index int, focused bool, width, size, cells int) []string {
	h, c := d.data.Harnesses[index], d.choices[index]
	hue, _ := d.hue(h.Name)
	box := "[ ]"
	if c.locked {
		box = "[=]"
	} else if c.on {
		box = "[x]"
	}
	title := fit(" "+box+" "+clean(h.Name), 18)
	edge, name := t.fg(colRule, "▌"), t.fg(colText, title)
	if c.on {
		edge, name = t.fg(hue, "█"), t.bold(hue, title)
	}
	if !t.Color {
		edge = pick(c.on, "|", " ")
	}
	if focused {
		name = t.focus(title)
	}
	lane := ""
	for _, typ := range typeOrder {
		lane += strings.Repeat(supportCell(t, h.Support[typ], hue, false), cells) + " "
	}
	out := []string{edge + name + "  " + strings.TrimRight(lane, " ")}
	detail := []string{accepts(h), target(h, Resource{ID: "<id>", Type: "skill"})}
	if h.Missing {
		detail[0] = "not installed, get it: " + clean(h.Setup)
	}
	for _, l := range detail[:min(len(detail), max(1, size-2))] {
		out = append(out, edge+strings.Repeat(" ", 20)+t.fg(colMuted, strings.TrimRight(fit(l, width-21), " ")))
	}
	if size > 2 {
		out = append(out, "")
	}
	return out
}

// accepts sums up a harness in words, for readers who cannot rely on colour.
func accepts(h Harness) string {
	var degraded, none []string
	for _, typ := range typeOrder {
		switch h.Support[typ] {
		case SupportNone:
			none = append(none, typ+"s")
		case SupportDegraded:
			degraded = append(degraded, typ+"s")
		}
	}
	var parts []string
	if len(none) > 0 {
		parts = append(parts, "skips "+strings.Join(none, ", "))
	}
	if len(degraded) > 0 {
		parts = append(parts, "degraded "+strings.Join(degraded, ", "))
	}
	if len(parts) == 0 {
		return "everything native"
	}
	return strings.Join(parts, "; ") + "; rest native"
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
	return out, [][2]string{{"space", "toggle"}, {"n/p", "resource"}, {"right", "plan"}, {"left", "back"}, {"tab", "screens"}, {"x", "drop"}, {"u", "undo"}}
}

func (d *Dashboard) choiceList(t Theme, height int) []string {
	var lines []string
	at, group := 0, ""
	for i, c := range d.choices {
		if c.group == groupHarnesses {
			continue
		}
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
			b.WriteString(strings.Repeat(paint(typ, i, slices.Contains(chunk, focus)), perItem))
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

func (d *Dashboard) viewFinder(t Theme, f *finder, width, height int) ([]string, [][2]string) {
	caret := "█"
	if !t.Color {
		caret = "_"
	}
	marks := ""
	if n := len(f.marked); n > 0 {
		marks = fmt.Sprintf("%d marked", n)
	}
	count := fmt.Sprintf("%d of %d resources", len(f.found), len(d.data.Resources))
	out := []string{
		spread(t.bold(colText, count), t.bold(colAccent, marks), width),
		t.fg(colAccent, "/ ") + t.bold(colText, strings.TrimLeft(f.query, " ")) + t.fg(colAccent, caret),
		"",
	}
	keys := [][2]string{{"type", "search"}, {"up/down", "move"}, {"enter", "mark"}, {"left", "back"}, {"esc", "clear"}, {"tab", "screens"}}
	if len(f.found) == 0 {
		return append(out, t.fg(colMuted, "No match. Try fewer words.")), keys
	}
	rows := height - len(out)
	d.page = max(1, rows)
	left := width
	if width >= 100 {
		left = width * 11 / 20
	}
	var list []string
	shown := d.shown()
	start := clamp(f.row-rows/2, 0, max(0, len(f.found)-rows))
	for i := start; i < min(len(f.found), start+rows); i++ {
		r := d.byID[f.found[i]]
		mark := " "
		if f.locked(r.ID) {
			mark = "="
		} else if f.marked[r.ID] {
			mark = "+"
		}
		idWidth := max(16, left-7-11-20-len(shown))
		plain := fmt.Sprintf(" %s %s %s %s ", mark, fit(clean(r.ID), idWidth), fit(r.Type, 10), fit(r.Category, 18))
		if i == f.row {
			plain = t.focus(plain)
		} else {
			cut := len([]rune(" x ")) + idWidth
			runes := []rune(plain)
			plain = t.fg(colText, string(runes[:cut])) + t.fg(colMuted, string(runes[cut:]))
		}
		for _, i := range shown {
			h := d.data.Harnesses[i]
			color, _ := d.hue(h.Name)
			plain += supportCell(t, h.Support[r.Type], color, false)
		}
		list = append(list, plain)
	}
	if width < 100 {
		return append(out, list...), keys
	}
	detail := d.detail(t, f, d.byID[f.found[f.row]], width-left-3)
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

func (d *Dashboard) detail(t Theme, f *finder, r Resource, width int) []string {
	state := f.states[2]
	if f.locked(r.ID) {
		state = f.states[0]
	} else if f.marked[r.ID] {
		state = f.states[1]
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
	for _, i := range d.shown() {
		h := d.data.Harnesses[i]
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
		return []string{t.bold(colText, "This project is not set up yet"), t.fg(colMuted, "Start with Harness, then choose resources.")}, keys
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
