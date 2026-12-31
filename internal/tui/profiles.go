package tui

import (
	"fmt"
	"sort"
	"strings"
)

// Profile is a named bundle. IDs holds everything it installs, inherited
// resources included.
type Profile struct {
	ID, Name, Description string
	Extends               []string
	IDs                   []string
}

// NewProfile is a profile the user asked to create. Resources holds only what
// it adds to the profiles it extends.
type NewProfile struct {
	ID, Name, Description string
	Extends               []string
	Resources             []string
}

const (
	profileList = iota
	profileBase
	profileResources
	profileName
)

// profileDraft is the profile being written. It survives visits to other
// screens.
type profileDraft struct {
	step    int
	row     int // 0 is "New profile", then one row per profile
	baseRow int
	bases   map[string]bool
	pick    finder
	field   int
	fields  [2]string // name, description
	notice  string
}

func (d *Dashboard) resetDraft(bases ...string) {
	row := d.draft.row
	d.draft = profileDraft{row: row, bases: map[string]bool{}}
	for _, id := range bases {
		d.draft.bases[id] = true
	}
	d.draft.pick = finder{
		marked: map[string]bool{},
		locked: func(id string) bool { return d.inherited()[id] },
		states: [3]string{"from the base", "added", "not in this profile"},
	}
	d.refind(&d.draft.pick)
}

func (d *Dashboard) baseIDs() []string {
	var out []string
	for _, p := range d.data.Profiles {
		if d.draft.bases[p.ID] {
			out = append(out, p.ID)
		}
	}
	return out
}

func (d *Dashboard) inherited() map[string]bool {
	out := map[string]bool{}
	for _, p := range d.data.Profiles {
		if d.draft.bases[p.ID] {
			for _, id := range p.IDs {
				out[id] = true
			}
		}
	}
	return out
}

// added lists the marked resources that no base already brings.
func (d *Dashboard) added() []string {
	inherited := d.inherited()
	var out []string
	for id := range d.draft.pick.marked {
		if !inherited[id] {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// slug turns a name into an ID that is safe as a file name everywhere.
func slug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// draftProblem explains why the profile cannot be created, or returns "".
func (d *Dashboard) draftProblem() string {
	id := slug(d.draft.fields[0])
	switch {
	case len(d.added()) == 0 && len(d.inherited()) == 0:
		return "This profile is empty. Go back and pick a base or a resource."
	case strings.TrimSpace(d.draft.fields[0]) == "":
		return "Type a name."
	case id == "":
		return "The name needs at least one letter a-z or digit."
	case len(id) > 64:
		return "This name is too long."
	}
	for _, p := range d.data.Profiles {
		if strings.EqualFold(p.ID, id) {
			return "Profile " + clean(p.ID) + " already exists. Choose another name."
		}
	}
	return ""
}

// profileKey handles the profile screen and reports whether to finish.
func (d *Dashboard) profileKey(key string) bool {
	f := &d.draft
	if d.data.ProfilesErr != nil {
		return false
	}
	f.notice = ""
	switch f.step {
	case profileList:
		if key != "confirm" && key != "right" {
			f.row = move(f.row, key, len(d.data.Profiles)+1, d.page)
			return false
		}
		if f.row > 0 {
			d.resetDraft(d.data.Profiles[f.row-1].ID)
			f.baseRow = f.row - 1
		}
		f.step = profileBase
		if len(d.data.Profiles) == 0 {
			f.step = profileResources
		}
	case profileBase:
		switch key {
		case "toggle":
			id := d.data.Profiles[f.baseRow].ID
			f.bases[id] = !f.bases[id]
		case "confirm", "right":
			f.step = profileResources
		default:
			f.baseRow = move(f.baseRow, key, len(d.data.Profiles), d.page)
		}
	case profileResources:
		if key == "right" {
			if len(d.added()) == 0 && len(d.inherited()) == 0 {
				f.notice = "Press enter on a resource to add it first."
				return false
			}
			f.step = profileName
			return false
		}
		d.finderKey(&f.pick, key)
	case profileName:
		text := &f.fields[f.field]
		switch key {
		case "up", "down":
			f.field = 1 - f.field
		case "confirm":
			if f.field == 0 && strings.TrimSpace(*text) != "" && slug(*text) != "" {
				f.field = 1
				return false
			}
			if f.notice = d.draftProblem(); f.notice != "" {
				return false
			}
			d.result = Result{Action: ActionProfile, Profile: NewProfile{
				ID: slug(f.fields[0]), Name: strings.TrimSpace(f.fields[0]), Description: strings.TrimSpace(f.fields[1]),
				Extends: d.baseIDs(), Resources: d.added(),
			}}
			return true
		case "backspace":
			if r := []rune(*text); len(r) > 0 {
				*text = string(r[:len(r)-1])
			}
		case "toggle":
			*text += " "
		default:
			if len([]rune(key)) == 1 && len([]rune(*text)) < 200 {
				*text += clean(key)
			}
		}
	}
	return false
}

// profileBack returns to the previous step and reports whether there was one.
func (d *Dashboard) profileBack() bool {
	f := &d.draft
	if f.step == profileList {
		return false
	}
	f.notice = ""
	f.step--
	if f.step == profileBase && len(d.data.Profiles) == 0 {
		f.step = profileList
	}
	return true
}

func (d *Dashboard) viewProfiles(t Theme, width, height int) ([]string, [][2]string) {
	if d.data.ProfilesErr != nil {
		out := []string{t.bold(colAlarm, "The profiles could not be read")}
		for _, l := range wrap(clean(d.data.ProfilesErr.Error()), width, 4) {
			out = append(out, t.fg(colMuted, l))
		}
		return out, [][2]string{{"left", "back"}, {"tab", "screens"}}
	}
	switch d.draft.step {
	case profileBase:
		return d.viewProfileBase(t, width, height)
	case profileResources:
		title := fmt.Sprintf("Add resources: %d from the base, %d added", len(d.inherited()), len(d.added()))
		out := []string{d.draftHead(t, title, width)}
		body, _ := d.viewFinder(t, &d.draft.pick, width, height-1)
		return append(out, body...), [][2]string{{"type", "search"}, {"enter", "add"}, {"right", "next"}, {"left", "back"}, {"esc", "clear"}, {"tab", "screens"}}
	case profileName:
		return d.viewProfileName(t, width)
	}
	return d.viewProfileList(t, width, height)
}

// draftHead shows the notice, when there is one, in place of the title.
func (d *Dashboard) draftHead(t Theme, title string, width int) string {
	color := colText
	if d.draft.notice != "" {
		title, color = d.draft.notice, colAccent
	}
	return t.bold(color, strings.TrimRight(fit(title, width), " "))
}

func (d *Dashboard) viewProfileList(t Theme, width, height int) ([]string, [][2]string) {
	out := []string{
		t.bold(colText, plural(len(d.data.Profiles), "profile")),
		t.fg(colMuted, strings.TrimRight(fit("Start from nothing, or open a profile to use it as a base.", width), " ")),
		"",
	}
	label := "+ New profile"
	if len(d.draft.bases)+len(d.draft.pick.marked) > 0 || d.draft.fields[0] != "" {
		label = "+ Continue the new profile"
	}
	rows := []string{label}
	for _, p := range d.data.Profiles {
		rows = append(rows, d.profileRow(p, ""))
	}
	list, left := d.rows(t, rows, d.draft.row, width, height-len(out))
	var detail []string
	if d.draft.row > 0 {
		detail = d.profileDetail(t, d.data.Profiles[d.draft.row-1], width-left-3, height-len(out))
	}
	return append(out, columns(list, detail, left)...), [][2]string{{"up/down", "move"}, {"enter", "open"}, {"left", "back"}, {"tab", "screens"}}
}

func (d *Dashboard) viewProfileBase(t Theme, width, height int) ([]string, [][2]string) {
	out := []string{
		d.draftHead(t, "Which profiles should it build on?", width),
		t.fg(colMuted, strings.TrimRight(fit(fmt.Sprintf("Optional. %s inherited; later changes to a base follow.", plural(len(d.inherited()), "resource")), width), " ")),
		"",
	}
	var rows []string
	for _, p := range d.data.Profiles {
		rows = append(rows, d.profileRow(p, pick(d.draft.bases[p.ID], "[x] ", "[ ] ")))
	}
	list, left := d.rows(t, rows, d.draft.baseRow, width, height-len(out))
	detail := d.profileDetail(t, d.data.Profiles[d.draft.baseRow], width-left-3, height-len(out))
	return append(out, columns(list, detail, left)...), [][2]string{{"up/down", "move"}, {"space", "choose"}, {"right", "next"}, {"left", "back"}, {"tab", "screens"}}
}

func (d *Dashboard) profileRow(p Profile, box string) string {
	return box + fit(clean(p.ID), 30) + fmt.Sprintf(" %4d", len(p.IDs))
}

// rows draws a scrolling list and returns its width, which leaves room for a
// detail column on wide terminals.
func (d *Dashboard) rows(t Theme, rows []string, at, width, height int) ([]string, int) {
	left := width
	if width >= 90 {
		left = 42
	}
	height = max(1, height)
	d.page = height
	start := clamp(at-height/2, 0, max(0, len(rows)-height))
	var out []string
	for i := start; i < min(len(rows), start+height); i++ {
		row := fit(" "+rows[i], left)
		if i == at {
			out = append(out, t.focus(row))
		} else {
			out = append(out, t.fg(pickInt(strings.Contains(rows[i], "[x]") || i == 0 && rows[i][0] == '+', colAccent, colText), strings.TrimRight(row, " ")))
		}
	}
	return out, left
}

func (d *Dashboard) profileDetail(t Theme, p Profile, width, height int) []string {
	if width < 30 {
		return nil
	}
	out := []string{t.bold(colAccent, strings.TrimRight(fit(clean(p.Name), width), " "))}
	for _, l := range wrap(clean(p.Description), width, 3) {
		out = append(out, t.fg(colText, l))
	}
	if len(p.Extends) > 0 {
		for _, l := range wrap("Based on "+clean(strings.Join(p.Extends, ", ")), width, 2) {
			out = append(out, t.fg(colAccent, l))
		}
	}
	out = append(out, "")
	room := max(1, height-len(out)-1)
	for i, id := range p.IDs {
		if i == room {
			out = append(out, t.fg(colMuted, fmt.Sprintf("and %d more", len(p.IDs)-room)))
			break
		}
		out = append(out, t.fg(colMuted, strings.TrimRight(fit(clean(id), width), " ")))
	}
	return out
}

func columns(left, right []string, width int) []string {
	var out []string
	for i := 0; i < max(len(left), len(right)); i++ {
		l, r := "", ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		if r == "" {
			out = append(out, l)
			continue
		}
		out = append(out, pad(l, width+3)+r)
	}
	return out
}

func (d *Dashboard) viewProfileName(t Theme, width int) ([]string, [][2]string) {
	f := &d.draft
	out := []string{d.draftHead(t, "Name your profile", width), ""}
	for i, label := range []string{"Name", "Description"} {
		value := []rune(f.fields[i])
		if room := max(1, width-16); len(value) > room {
			value = value[len(value)-room:]
		}
		caret, color := "", colMuted
		if i == f.field {
			caret, color = pick(t.Color, "█", "_"), colAccent
		}
		out = append(out, t.bold(color, fit(label, 14))+t.bold(colText, string(value))+t.fg(colAccent, caret))
	}
	line := func(label, value string) {
		for i, l := range wrap(clean(value), width-14, 3) {
			out = append(out, t.fg(colMuted, fit(pick(i == 0, label, ""), 14))+t.fg(colText, l))
		}
	}
	id := slug(f.fields[0])
	if id == "" {
		id = "<name>"
	}
	bases := strings.Join(d.baseIDs(), ", ")
	if bases == "" {
		bases = "nothing"
	}
	added := d.added()
	out = append(out, "")
	line("File", d.data.ProfilesDir+"/"+id+".yaml")
	line("Based on", bases)
	line("Adds", fmt.Sprintf("%d: %s", len(added), strings.Join(added, ", ")))
	line("In total", plural(len(added)+len(d.inherited()), "resource"))
	action := "next field"
	if f.field == 1 {
		action = "create"
	}
	return out, [][2]string{{"type", "edit"}, {"up/down", "field"}, {"enter", action}, {"left", "back"}, {"tab", "screens"}}
}
