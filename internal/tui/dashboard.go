package tui

import (
	"slices"
	"sort"
	"strings"

	"github.com/Hassan-ach/bagent/internal/search"
)

// Support says how a harness receives a resource type.
type Support int

const (
	SupportNone Support = iota
	SupportDegraded
	SupportNative
)

type Resource struct {
	ID, Type, Category, Version, Description string

	Installed bool
}

type Harness struct {
	Name string
	// Configured harnesses are already part of the project and stay on.
	Configured bool
	// Missing harnesses have no program on this computer. They stay hidden
	// until the user asks for them; Setup tells how to get the program.
	Missing bool
	Setup   string
	Support map[string]Support
	// Target is the path or config key that receives a resource.
	Target func(typ, id string) string
}

type Facet struct {
	Name string
	IDs  []string
	// On preselects the facet; Locked keeps it on.
	On, Locked bool
}

type PlanLine struct{ Kind, ID, Version string }

type Problem struct{ Kind, ID, Path, Message string }

// Data is everything the dashboard shows. The callbacks only read: the
// dashboard never writes, it returns a Result for the caller to apply.
type Data struct {
	Project     string
	Note        string
	Conflict    string
	Initialized bool

	Resources  []Resource
	Languages  []Facet
	Strategies []Facet
	Baseline   []string
	Profiles   []Profile
	// ProfilesErr disables profile creation: IDs could not be checked.
	ProfilesErr error
	ProfilesDir string
	Harnesses   []Harness
	// Suggested is the harness under the cursor on first run. Nothing is
	// selected for the user.
	Suggested string

	Search func(query string) []string
	Plan   func(ids []string) ([]PlanLine, error)
	Check  func() ([]Problem, error)
}

type Action int

const (
	ActionQuit Action = iota
	ActionApply
	ActionSync
	ActionProfile
)

type Result struct {
	Action     Action
	IDs        []string
	Languages  []string
	Strategies []string
	Harnesses  []string
	Profile    NewProfile
}

type screen int

const (
	screenHome screen = iota
	screenHarness
	screenCompose
	screenCatalog
	screenPlan
	screenDoctor
	screenProfiles
	screenCount
)

type choice struct {
	group  string
	name   string
	ids    []string
	on     bool
	locked bool
}

const (
	groupLanguages  = "Languages"
	groupStrategies = "Strategies"
	groupBaseline   = "Baseline"
	groupHarnesses  = "Harnesses"
)

var typeOrder = []string{"skill", "agent", "command", "rule", "workflow", "automation"}

// finder is a searchable list of catalog resources with marks.
type finder struct {
	query  string
	found  []string
	row    int
	marked map[string]bool
	// locked resources are already there; states names locked, marked, other.
	locked func(id string) bool
	states [3]string
}

// Dashboard is the pure state behind the full-screen interface: keys go in
// through HandleKey, a frame comes out of View.
type Dashboard struct {
	data   Data
	byID   map[string]Resource
	screen screen
	trail  []screen
	result Result

	// choosing is on while the user points at another screen in the header.
	choosing bool
	target   screen
	// wanted is the screen to reach once a harness is chosen.
	wanted screen
	notice string

	menu    int
	choices []choice
	cursor  int // absolute, always past the harness choices
	harness int // row on the Harness screen
	// showMissing lists the harnesses that are not on this computer too.
	showMissing bool
	focusID     string
	dropped     []string
	plan        []PlanLine
	planErr     error
	scroll      int
	issues      []Problem
	issErr      error
	page        int
	finder      // the Catalog screen
	draft       profileDraft
}

func NewDashboard(data Data) *Dashboard {
	d := &Dashboard{data: data, byID: map[string]Resource{}, page: 10, wanted: screenCompose}
	d.finder = finder{
		marked: map[string]bool{},
		locked: func(id string) bool { return d.byID[id].Installed },
		states: [3]string{"installed", "marked", "not installed"},
	}
	for i, r := range data.Resources {
		r.Description = clean(r.Description)
		r.Category = clean(r.Category)
		data.Resources[i] = r
		d.byID[r.ID] = r
	}
	facets := func(group string, list []Facet) {
		for _, f := range list {
			d.choices = append(d.choices, choice{group: group, name: f.Name, ids: f.IDs, on: f.On || f.Locked, locked: f.Locked})
		}
	}
	for _, h := range data.Harnesses {
		if h.Configured {
			d.menu = int(screenCompose) - 1
		}
		d.choices = append(d.choices, choice{group: groupHarnesses, name: h.Name, on: h.Configured, locked: h.Configured})
	}
	d.showMissing = d.missing() == len(data.Harnesses)
	for row, i := range d.shown() {
		if !data.Initialized && data.Harnesses[i].Name == data.Suggested {
			d.harness = row
		}
	}
	d.cursor = len(d.choices)
	facets(groupLanguages, data.Languages)
	facets(groupStrategies, data.Strategies)
	if len(data.Baseline) > 0 {
		d.choices = append(d.choices, choice{group: groupBaseline, name: "baseline", ids: data.Baseline, on: !data.Initialized})
	}
	d.refind(&d.finder)
	d.resetDraft()
	return d
}

func (d *Dashboard) Result() Result { return d.result }

// NewIDs lists the resources the project does not have yet, in the order they
// were asked for.
func (d *Dashboard) NewIDs() []string {
	seen := map[string]bool{}
	for _, id := range d.dropped {
		seen[id] = true
	}
	var out []string
	add := func(ids []string) {
		for _, id := range ids {
			if !seen[id] && !d.byID[id].Installed {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	for _, c := range d.choices {
		if c.on && c.group == groupBaseline {
			add(c.ids)
		}
	}
	for _, c := range d.choices {
		if c.on && !c.locked && c.group != groupBaseline {
			add(c.ids)
		}
	}
	marked := make([]string, 0, len(d.marked))
	for id := range d.marked {
		marked = append(marked, id)
	}
	sort.Strings(marked)
	add(marked)
	return out
}

// set is what the project will hold: installed resources plus new ones,
// grouped by type.
func (d *Dashboard) set() map[string][]string {
	out := map[string][]string{}
	for _, r := range d.data.Resources {
		if r.Installed {
			out[r.Type] = append(out[r.Type], r.ID)
		}
	}
	for _, id := range d.NewIDs() {
		if r, ok := d.byID[id]; ok {
			out[r.Type] = append(out[r.Type], id)
		}
	}
	for t := range out {
		sort.Strings(out[t])
	}
	return out
}

func flatten(set map[string][]string) []string {
	var out []string
	for _, t := range typeOrder {
		out = append(out, set[t]...)
	}
	return out
}

func (d *Dashboard) on(group string, onlyNew bool) []string {
	var out []string
	for _, c := range d.choices {
		if c.group == group && c.on && (!onlyNew || !c.locked) {
			out = append(out, c.name)
		}
	}
	return out
}

func (d *Dashboard) harnesses() []Harness {
	var out []Harness
	for _, h := range d.data.Harnesses {
		if slices.Contains(d.on(groupHarnesses, false), h.Name) {
			out = append(out, h)
		}
	}
	return out
}

func absent(h Harness) bool { return h.Missing && !h.Configured }

// missing counts the harnesses that are not on this computer.
func (d *Dashboard) missing() int {
	n := 0
	for _, h := range d.data.Harnesses {
		if absent(h) {
			n++
		}
	}
	return n
}

// shown lists the harnesses on screen as indexes into the data: the ones on
// this computer, then the others once the user asked for them.
func (d *Dashboard) shown() []int {
	var present, others []int
	for i, h := range d.data.Harnesses {
		if absent(h) {
			others = append(others, i)
		} else {
			present = append(present, i)
		}
	}
	if d.showMissing {
		return append(present, others...)
	}
	return present
}

// hidden counts the harnesses behind the "not installed" row.
func (d *Dashboard) hidden() int { return len(d.data.Harnesses) - len(d.shown()) }

// blocked explains why the plan cannot be applied, or returns "".
func (d *Dashboard) blocked() string {
	switch {
	case d.planErr != nil:
		return clean(d.planErr.Error())
	case len(d.on(groupHarnesses, false)) == 0:
		return "Choose at least one harness first."
	case len(d.NewIDs()) == 0 && !d.data.Initialized:
		return "Pick at least one resource first."
	case len(d.NewIDs()) == 0 && len(d.on(groupHarnesses, true)) == 0:
		return "Nothing new to write."
	}
	return ""
}

func (d *Dashboard) refind(f *finder) {
	f.row = 0
	if strings.TrimSpace(f.query) != "" && d.data.Search != nil {
		f.found = d.data.Search(f.query)
		return
	}
	f.found = f.found[:0:0]
	for _, r := range d.data.Resources {
		if search.Match(f.query, r.ID, r.Type, r.Category, r.Description) {
			f.found = append(f.found, r.ID)
		}
	}
}

func (d *Dashboard) open(s screen) {
	d.choosing, d.wanted, d.notice = false, screenCompose, ""
	if d.needsHarness(s) {
		d.wanted, d.notice = s, "Choose a harness first, then "+screenNames[s]+" opens."
		s = screenHarness
	}
	if s != d.screen {
		// Reopening a visited screen rewinds to it, so back never loops.
		trail := append(d.trail, d.screen)
		for i, visited := range trail {
			if visited == s {
				trail = trail[:i]
				break
			}
		}
		d.trail = trail
	}
	d.screen = s
	switch s {
	case screenPlan:
		d.scroll, d.plan, d.planErr = 0, nil, nil
		if d.data.Plan != nil {
			d.plan, d.planErr = d.data.Plan(d.NewIDs())
		}
	case screenDoctor:
		d.scroll, d.issues, d.issErr = 0, nil, nil
		if d.data.Check != nil && d.data.Initialized {
			d.issues, d.issErr = d.data.Check()
		}
	}
}

// needsHarness reports whether s stays closed until a harness is chosen: the
// harness decides what the other choices are worth.
func (d *Dashboard) needsHarness(s screen) bool {
	return (s == screenCompose || s == screenCatalog || s == screenPlan) && len(d.on(groupHarnesses, false)) == 0
}

// back returns to the screen the user came from.
func (d *Dashboard) back() {
	previous := screenHome
	if n := len(d.trail); n > 0 {
		previous = d.trail[n-1]
	}
	d.open(previous)
}

// HandleKey updates the state and reports whether the dashboard is done.
// Tab and digits only point at a screen and enter opens it. Left and esc go
// back to the previous screen; right continues the setup but never writes.
func (d *Dashboard) HandleKey(key string) bool {
	if key == "quit" {
		return true
	}
	if d.screen == screenHome {
		return d.homeKey(key)
	}
	if d.choosing {
		d.chooseKey(key)
		return false
	}
	typing := d.typing()
	switch {
	case key == "esc" && d.activeFinder() != nil && d.activeFinder().query != "":
		d.activeFinder().query = ""
		d.refind(d.activeFinder())
		return false
	case key == "esc" || key == "left" || (key == "backspace" && !typing):
		if d.screen == screenProfiles && d.profileBack() {
			return false
		}
		d.back()
		return false
	case key == "tab" || key == "backtab":
		d.choosing, d.target = true, d.screen
		d.chooseKey(key)
		return false
	case !typing && key >= "1" && key <= "6" && len(key) == 1:
		d.choosing, d.target = true, screen(key[0]-'0')
		return false
	case !typing && key == "q":
		return true
	}
	switch d.screen {
	case screenHarness:
		d.harnessKey(key)
	case screenCompose:
		d.composeKey(key)
	case screenCatalog:
		d.finderKey(&d.finder, key)
	case screenProfiles:
		return d.profileKey(key)
	case screenPlan:
		if key == "confirm" {
			if d.blocked() != "" {
				return false
			}
			d.result = Result{
				Action: ActionApply, IDs: d.NewIDs(),
				Languages: d.on(groupLanguages, true), Strategies: d.on(groupStrategies, true),
				Harnesses: d.on(groupHarnesses, false),
			}
			return true
		}
		d.scroll = move(d.scroll, key, len(d.plan), d.page)
	case screenDoctor:
		switch key {
		case "confirm":
			if !d.data.Initialized || d.issErr != nil || len(d.issues) == 0 {
				return false
			}
			d.result = Result{Action: ActionSync}
			return true
		case "r":
			d.open(screenDoctor)
		default:
			d.scroll = move(d.scroll, key, len(d.issues), d.page)
		}
	}
	return false
}

// activeFinder is the search list under the keyboard, if any.
func (d *Dashboard) activeFinder() *finder {
	switch {
	case d.screen == screenCatalog:
		return &d.finder
	case d.screen == screenProfiles && d.draft.step == profileResources:
		return &d.draft.pick
	}
	return nil
}

// typing reports whether letters and digits are text here.
func (d *Dashboard) typing() bool {
	return d.activeFinder() != nil || d.screen == screenProfiles && d.draft.step == profileName
}

func (d *Dashboard) homeKey(key string) bool {
	d.menu = int(point(screen(d.menu+1), key)) - 1
	switch key {
	case "confirm":
		d.open(screen(d.menu + 1))
	case "q":
		return true
	}
	return false
}

func (d *Dashboard) chooseKey(key string) {
	d.target = point(d.target, key)
	switch key {
	case "confirm":
		d.open(d.target)
	case "esc", "backspace":
		d.choosing = false
	}
}

// point moves a selection over the screens, wrapping at both ends.
func point(at screen, key string) screen {
	const n = screenCount - 1
	switch key {
	case "right", "down", "tab", "j", "l":
		return at%n + 1
	case "left", "up", "backtab", "k", "h":
		return (at+n-2)%n + 1
	case "1", "2", "3", "4", "5", "6":
		return screen(key[0] - '0')
	}
	return at
}

func (d *Dashboard) harnessKey(key string) {
	shown := d.shown()
	rows := len(shown)
	if d.hidden() > 0 {
		rows++
	}
	if rows == 0 {
		return
	}
	onMore := d.harness == len(shown)
	switch key {
	case "toggle":
		d.notice = ""
		if onMore {
			// The cursor lands on the first harness it reveals.
			d.showMissing = true
			return
		}
		if c := &d.choices[shown[d.harness]]; !c.locked {
			c.on = !c.on
		}
	case "confirm", "right":
		if d.needsHarness(d.wanted) {
			d.notice = "Press space to show the harnesses that are not installed."
			if !onMore {
				d.notice = "Press space to choose " + clean(d.choices[shown[d.harness]].name) + ", then enter to continue."
			}
			return
		}
		d.open(d.wanted)
	default:
		d.harness = move(d.harness, key, rows, d.page)
	}
}

func (d *Dashboard) composeKey(key string) {
	all := flatten(d.set())
	at := indexOf(all, d.focusID)
	switch key {
	case "toggle":
		if d.cursor < len(d.choices) && !d.choices[d.cursor].locked {
			d.choices[d.cursor].on = !d.choices[d.cursor].on
		}
	case "n", "p":
		if len(all) == 0 {
			return
		}
		step := 1
		if key == "p" {
			step = len(all) - 1
		}
		d.focusID = all[(at+step)%len(all)]
	case "x":
		if len(all) == 0 || d.byID[all[at]].Installed {
			return
		}
		d.dropped = append(d.dropped, all[at])
		if len(all) > 1 {
			d.focusID = all[(at+1)%len(all)]
		}
	case "u":
		if n := len(d.dropped); n > 0 {
			d.focusID = d.dropped[n-1]
			d.dropped = d.dropped[:n-1]
		}
	case "confirm", "right":
		d.open(screenPlan)
	default:
		first := len(d.data.Harnesses)
		d.cursor = first + move(d.cursor-first, key, len(d.choices)-first, d.page)
	}
}

func (d *Dashboard) finderKey(f *finder, key string) {
	switch key {
	case "confirm":
		if len(f.found) == 0 {
			return
		}
		id := f.found[f.row]
		if f.locked(id) {
			return
		}
		if f.marked[id] {
			delete(f.marked, id)
			return
		}
		f.marked[id] = true
		for i, dropped := range d.dropped {
			if f == &d.finder && dropped == id {
				d.dropped = append(d.dropped[:i:i], d.dropped[i+1:]...)
				break
			}
		}
	case "backspace":
		if r := []rune(f.query); len(r) > 0 {
			f.query = string(r[:len(r)-1])
			d.refind(f)
		}
	case "toggle":
		f.query += " "
		d.refind(f)
	case "left", "right", "":
	case "up", "down", "pageup", "pagedown", "home", "end":
		f.row = move(f.row, key, len(f.found), d.page)
	default:
		f.query += clean(key)
		d.refind(f)
	}
}

func move(at int, key string, n, page int) int {
	switch key {
	case "up", "k":
		at--
	case "down", "j":
		at++
	case "pageup":
		at -= page
	case "pagedown":
		at += page
	case "home":
		at = 0
	case "end":
		at = n - 1
	}
	return clamp(at, 0, max(0, n-1))
}

// indexOf falls back to the first element, so a cursor always has a home.
func indexOf(list []string, want string) int {
	for i, v := range list {
		if v == want {
			return i
		}
	}
	return 0
}
