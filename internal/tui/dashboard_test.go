package tui

import (
	"errors"
	"io"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func testData() Data {
	full := map[string]Support{"skill": SupportNative, "agent": SupportNative, "rule": SupportNative}
	return Data{
		Project: "demo", Conflict: "fail",
		Resources: []Resource{
			{ID: "alpha", Type: "skill", Category: "general", Version: "0.1.0", Description: "First skill"},
			{ID: "beta", Type: "agent", Category: "general", Version: "0.1.0", Description: "An \x1b[31magent"},
			{ID: "gamma", Type: "rule", Category: "rules", Version: "0.1.0"},
			{ID: "delta", Type: "skill", Category: "general", Version: "0.1.0"},
		},
		Languages:  []Facet{{Name: "go", IDs: []string{"alpha", "beta"}, On: true}, {Name: "rust", IDs: []string{"delta"}}},
		Strategies: []Facet{{Name: "tdd", IDs: []string{"alpha"}}},
		Baseline:   []string{"gamma"},
		Harnesses: []Harness{
			{Name: "opencode", Support: full, Target: func(typ, id string) string { return ".opencode/" + typ + "s/" + id }},
			{Name: "cursor", Support: map[string]Support{"skill": SupportDegraded, "rule": SupportNative}},
		},
		Suggested: "opencode",
		Profiles: []Profile{
			{ID: "core", Name: "Core", IDs: []string{"alpha", "gamma"}},
			{ID: "team", Name: "Team", Description: "For the team", Extends: []string{"core"}, IDs: []string{"alpha", "beta", "gamma"}},
		},
		ProfilesDir: "catalog/profiles",
		Plan: func(ids []string) ([]PlanLine, error) {
			var out []PlanLine
			for _, id := range ids {
				out = append(out, PlanLine{Kind: "add", ID: id, Version: "0.1.0"})
			}
			return out, nil
		},
	}
}

// ready is a first run whose harness is already chosen.
func ready() *Dashboard {
	d := NewDashboard(testData())
	d.choices[0].on = true
	d.menu = int(screenCompose) - 1
	return d
}

func press(d *Dashboard, keys ...string) bool {
	done := false
	for _, k := range keys {
		done = d.HandleKey(k)
	}
	return done
}

func text(d *Dashboard, w, h int) string {
	return StripANSI(strings.Join(d.View(Theme{Color: true}, w, h), "\n"))
}

func TestDashboardFirstRunAppliesSelection(t *testing.T) {
	d := ready()
	if got, want := d.NewIDs(), []string{"gamma", "alpha", "beta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("NewIDs = %v, want %v", got, want)
	}
	if press(d, "4", "confirm") {
		t.Fatal("opening the plan must not finish")
	}
	if !press(d, "confirm") {
		t.Fatal("confirm on the plan must finish")
	}
	want := Result{Action: ActionApply, IDs: []string{"gamma", "alpha", "beta"}, Languages: []string{"go"}, Harnesses: []string{"opencode"}}
	if got := d.Result(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Result = %+v, want %+v", got, want)
	}
}

func TestDashboardQuitNeverApplies(t *testing.T) {
	for _, keys := range [][]string{{"quit"}, {"q"}, {"2", "confirm", "q"}, {"4", "confirm", "quit"}, {"tab", "quit"}} {
		d := ready()
		if !press(d, keys...) {
			t.Fatalf("%v should finish", keys)
		}
		if d.Result().Action != ActionQuit {
			t.Fatalf("%v returned %+v", keys, d.Result())
		}
	}
}

func TestDashboardComposeDropAndUndo(t *testing.T) {
	d := ready()
	press(d, "2", "confirm", "n", "x") // alpha, beta, gamma: drops beta
	if got := d.NewIDs(); !reflect.DeepEqual(got, []string{"gamma", "alpha"}) {
		t.Fatalf("after drop: %v", got)
	}
	press(d, "u")
	if len(d.NewIDs()) != 3 {
		t.Fatalf("after undo: %v", d.NewIDs())
	}
	press(d, "home", "toggle") // go off
	if got := d.NewIDs(); !reflect.DeepEqual(got, []string{"gamma"}) {
		t.Fatalf("after unchecking go: %v", got)
	}
	press(d, "x")
	if len(d.NewIDs()) != 0 || !strings.Contains(text(d, 80, 24), "0 resources") {
		t.Fatalf("empty set: %v", d.NewIDs())
	}
	press(d, "p", "x", "confirm", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "Pick at least one resource") {
		t.Fatal("an empty first-run plan must not apply")
	}
}

func TestDashboardShowsHarnessGaps(t *testing.T) {
	d := ready()
	press(d, "1", "confirm", "home", "down", "toggle", "confirm")
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		got := text(d, size[0], size[1])
		for _, want := range []string{"cursor skips 1 (agents).", "(degraded)", ".opencode/skills/alpha", "canonical"} {
			if !strings.Contains(got, want) {
				t.Errorf("%v: missing %q in\n%s", size, want, got)
			}
		}
	}
	press(d, "n")
	if !strings.Contains(text(d, 120, 40), "no agent form, not rendered") {
		t.Error("unsupported type must be named")
	}
}

func TestDashboardExistingProject(t *testing.T) {
	data := testData()
	data.Initialized = true
	data.Resources[0].Installed = true
	data.Languages[0].Locked = true
	data.Harnesses[0].Configured = true
	d := NewDashboard(data)
	if len(d.NewIDs()) != 0 {
		t.Fatalf("a configured project must start with nothing new: %v", d.NewIDs())
	}
	press(d, "1", "confirm", "toggle", "confirm", "toggle", "x")
	if !d.choices[0].on || !d.choices[2].on || len(d.dropped) != 0 {
		t.Fatal("applied facets and installed resources cannot be removed here")
	}
	press(d, "4", "confirm", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "Nothing new to write") {
		t.Fatal("nothing new must not apply")
	}
	// A new harness alone is worth an apply.
	press(d, "1", "confirm", "home", "down", "toggle", "4", "confirm")
	if !strings.Contains(text(d, 80, 24), "Render installed resources for cursor?") || !press(d, "confirm") {
		t.Fatalf("adding a harness must apply:\n%s", text(d, 80, 24))
	}
	if got := d.Result(); len(got.IDs) != 0 || !reflect.DeepEqual(got.Harnesses, []string{"opencode", "cursor"}) {
		t.Fatalf("Result = %+v", got)
	}
}

func TestDashboardCatalog(t *testing.T) {
	d := ready()
	press(d, "3", "confirm", "d", "e", "l")
	if !reflect.DeepEqual(d.found, []string{"delta"}) {
		t.Fatalf("found %v", d.found)
	}
	press(d, "confirm")
	if !d.marked["delta"] || !strings.Contains(text(d, 120, 40), "1 marked") {
		t.Fatal("enter must mark")
	}
	press(d, "confirm")
	if d.marked["delta"] {
		t.Fatal("enter must unmark")
	}
	press(d, "confirm", "z", "confirm")
	if !strings.Contains(text(d, 80, 24), "No match") {
		t.Fatal("empty result must say so")
	}
	press(d, "backspace", "toggle", "g")
	if d.query != "del g" {
		t.Fatalf("query %q", d.query)
	}
	press(d, "esc")
	if d.query != "" || d.screen != screenCatalog || len(d.found) != 4 {
		t.Fatal("first esc clears the query")
	}
	press(d, "down", "pagedown", "up")
	if strings.Contains(strings.Join(d.View(Theme{Color: true}, 120, 40), ""), "\x1b[31m") {
		t.Fatal("escape sequences from the catalog must be stripped")
	}
	press(d, "esc")
	if d.screen != screenHome {
		t.Fatal("second esc goes home")
	}
	// Marking a dropped resource brings it back.
	press(d, "2", "confirm", "x", "3", "confirm", "a", "l", "p", "h", "confirm")
	if !slices.Contains(d.NewIDs(), "alpha") {
		t.Fatalf("marked after drop: %v", d.NewIDs())
	}
}

func TestDashboardUsesRankedSearch(t *testing.T) {
	data := testData()
	data.Search = func(q string) []string { return []string{"gamma", "alpha"} }
	d := NewDashboard(data)
	d.choices[0].on = true
	press(d, "3", "confirm", "x")
	if !reflect.DeepEqual(d.found, []string{"gamma", "alpha"}) {
		t.Fatalf("found %v", d.found)
	}
}

func TestDashboardPlanError(t *testing.T) {
	data := testData()
	data.Plan = func([]string) ([]PlanLine, error) { return nil, errors.New("dependency cycle") }
	d := NewDashboard(data)
	d.choices[0].on = true
	press(d, "4", "confirm", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "dependency cycle") {
		t.Fatal("a broken plan must be shown and never applied")
	}
}

func TestDashboardDoctor(t *testing.T) {
	d := ready()
	press(d, "5", "confirm", "confirm")
	if !strings.Contains(text(d, 80, 24), "not set up yet") {
		t.Fatal("doctor needs a project")
	}
	data := testData()
	data.Initialized = true
	var problems []Problem
	var failure error
	data.Check = func() ([]Problem, error) { return problems, failure }
	d = NewDashboard(data)
	press(d, "5", "confirm", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "No drift") {
		t.Fatal("clean project")
	}
	failure = errors.New("unreadable lockfile")
	press(d, "r", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "unreadable lockfile") {
		t.Fatal("check errors must be shown")
	}
	failure, problems = nil, []Problem{{Kind: "missing-file", ID: "alpha", Path: ".agents/skills/alpha/SKILL.md", Message: "managed file is missing"}}
	press(d, "r", "down")
	if !strings.Contains(text(d, 80, 24), "missing-file") || !press(d, "confirm") || d.Result().Action != ActionSync {
		t.Fatalf("sync: %+v\n%s", d.Result(), text(d, 80, 24))
	}
}

func TestDashboardFitsEveryTerminal(t *testing.T) {
	data := testData()
	data.Note = strings.Repeat("long note ", 30)
	for i := 0; i < 400; i++ {
		data.Baseline = append(data.Baseline, "r"+strings.Repeat("x", i%40)+string(rune('a'+i%26)))
	}
	for _, id := range data.Baseline[1:] {
		data.Resources = append(data.Resources, Resource{ID: id, Type: typeOrder[len(id)%3], Category: strings.Repeat("c", 30), Description: strings.Repeat("words and ", 40)})
	}
	for _, color := range []bool{true, false} {
		for _, size := range [][2]int{{20, 5}, {60, 18}, {79, 24}, {80, 24}, {99, 30}, {100, 30}, {120, 40}, {220, 70}} {
			d := NewDashboard(data)
			d.choices[0].on = true
			press(d, "2", "confirm", "end", "toggle")
			for i := 0; i < int(screenCount); i++ {
				lines := d.View(Theme{Color: color}, size[0], size[1])
				if len(lines) > size[1] {
					t.Errorf("screen %d %v: %d lines", d.screen, size, len(lines))
				}
				for _, l := range lines {
					if cells(l) > size[0] {
						t.Errorf("screen %d %v: %d cells: %q", d.screen, size, cells(l), StripANSI(l))
					}
					if !color && strings.Contains(l, "\x1b") {
						t.Fatalf("NO_COLOR output has escapes: %q", l)
					}
				}
				press(d, "tab", "confirm")
			}
		}
	}
}

func TestDashboardOnlyEnterOpensScreens(t *testing.T) {
	d := ready()
	for _, k := range []string{"down", "right", "tab", "2", "up", "left", "backtab", "5", "toggle", "esc"} {
		if d.HandleKey(k) || d.screen != screenHome {
			t.Fatalf("%q left home for screen %d", k, d.screen)
		}
	}
	press(d, "confirm")
	if d.screen != screenDoctor {
		t.Fatalf("enter opened %d", d.screen)
	}
	press(d, "tab")
	if d.screen != screenDoctor || !d.choosing || d.target != screenProfiles || !strings.Contains(text(d, 80, 24), "choose a screen") {
		t.Fatalf("tab must only point: %+v", d.target)
	}
	press(d, "right", "esc")
	if d.screen != screenDoctor || d.choosing {
		t.Fatal("esc cancels the choice")
	}
	press(d, "3", "confirm")
	if d.screen != screenCatalog {
		t.Fatalf("screen %d", d.screen)
	}
}

func TestDashboardLeftGoesBackFromEveryScreen(t *testing.T) {
	for _, key := range []string{"1", "2", "3", "4", "5"} {
		d := ready()
		press(d, key, "confirm", "left")
		if d.screen != screenHome {
			t.Errorf("left on screen %s stayed on %d", key, d.screen)
		}
	}
	d := ready()
	press(d, "confirm", "n")
	focus := d.focusID
	press(d, "confirm", "left")
	if d.screen != screenCompose || d.focusID != focus {
		t.Fatalf("left from plan: screen %d, focus %q, want %q", d.screen, d.focusID, focus)
	}
	press(d, "3", "confirm", "a", "left")
	if d.screen != screenCompose {
		t.Fatalf("left while searching went to %d", d.screen)
	}
}

func TestDashboardBackRetracesSteps(t *testing.T) {
	d := ready()
	press(d, "confirm", "confirm")
	if d.screen != screenPlan {
		t.Fatalf("screen %d", d.screen)
	}
	press(d, "esc")
	if d.screen != screenCompose {
		t.Fatalf("back from plan went to %d", d.screen)
	}
	press(d, "confirm", "backspace", "esc")
	if d.screen != screenHome || len(d.trail) != 0 {
		t.Fatalf("screen %d, trail %v", d.screen, d.trail)
	}
	press(d, "2", "confirm", "3", "confirm", "tab", "2", "confirm", "esc")
	if d.screen != screenHome {
		t.Fatalf("revisiting a screen must rewind, got %d", d.screen)
	}
}

func TestLogoWidth(t *testing.T) {
	for _, theme := range []Theme{{Color: true}, {}} {
		for _, tall := range []bool{true, false} {
			for _, l := range Logo(theme, tall) {
				if cells(l) != logoWidth {
					t.Errorf("logo row is %d cells, want %d", cells(l), logoWidth)
				}
			}
		}
	}
}

func TestDetectThemeHonoursNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if DetectTheme().Color {
		t.Error("NO_COLOR must disable colour")
	}
	t.Setenv("NO_COLOR", "")
	if !DetectTheme().Color {
		t.Error("colour is the default")
	}
}

// chunks delivers each string in its own Read, slowly, like a laggy terminal.
type chunks struct {
	parts []string
	gap   time.Duration
}

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.parts) == 0 {
		return 0, io.EOF
	}
	time.Sleep(c.gap)
	n := copy(p, c.parts[0])
	c.parts = c.parts[1:]
	return n, nil
}

func TestKeyReader(t *testing.T) {
	for _, c := range []struct {
		parts []string
		want  []string
	}{
		{[]string{"\x1b[A\x1b[B\x1b[C\x1b[D"}, []string{"up", "down", "right", "left"}},
		{[]string{"\x1bOA\x1bOB"}, []string{"up", "down"}},
		{[]string{"\x1b", "[", "B"}, []string{"down"}},
		{[]string{"\x1b[", "1;2A"}, []string{"up"}},
		{[]string{"\x1b[5~\x1b[6~\x1b[1~\x1b[4~\x1b[H\x1b[F\x1b[Z"}, []string{"pageup", "pagedown", "home", "end", "home", "end", "backtab"}},
		{[]string{"\x1b"}, []string{"esc"}},
		{[]string{"\x1b\x1b[A"}, []string{"esc", "up"}},
		{[]string{"\x1bq"}, []string{"esc", "q"}},
		{[]string{"\x1b[99x", "\x01"}, []string{"", ""}},
		{[]string{"\x03\t\r \x7fa"}, []string{"quit", "tab", "confirm", "toggle", "backspace", "a"}},
		{[]string{"\xc3", "\xa9"}, []string{"é"}},
		{[]string{"\x1b[27u\x1b[13u\x1b[9u\x1b[9;2u\x1b[32u\x1b[127u"}, []string{"esc", "confirm", "tab", "backtab", "toggle", "backspace"}},
		{[]string{"\x1b[1;1:1B\x1b[1;1:3B\x1b[27;1:3u"}, []string{"down", "", ""}},
		{[]string{"\x1b[99;5u\x1b[113u\x1b[233u\x1b[97;5u\x1b[57414u\x1b[57441u"}, []string{"quit", "q", "é", "", "confirm", ""}},
	} {
		k := newKeyReader(&chunks{parts: c.parts, gap: 5 * time.Millisecond})
		for i, want := range c.want {
			if got, err := k.read(); err != nil || got != want {
				t.Errorf("%q key %d = %q, %v; want %q", c.parts, i, got, err, want)
			}
		}
		if _, err := k.read(); !errors.Is(err, io.EOF) {
			t.Errorf("%q: want EOF, got %v", c.parts, err)
		}
	}
}

func TestDashboardHarnessComesFirst(t *testing.T) {
	d := NewDashboard(testData())
	if d.HandleKey("confirm"); d.screen != screenHarness {
		t.Fatalf("setup starts on %d", d.screen)
	}
	press(d, "confirm", "right")
	if d.screen != screenHarness || !strings.Contains(text(d, 80, 24), "Press space to choose opencode") {
		t.Fatalf("nothing opens without a harness:\n%s", text(d, 80, 24))
	}
	for _, key := range []string{"2", "3", "4"} {
		d = NewDashboard(testData())
		press(d, "1", "confirm", key, "confirm")
		if d.screen != screenHarness || d.notice == "" {
			t.Fatalf("screen %s opened without a harness", key)
		}
		press(d, "toggle", "confirm")
		if want := screen(key[0] - '0'); d.screen != want {
			t.Fatalf("after choosing: %d, want %d", d.screen, want)
		}
		press(d, "left", "left")
		if d.screen != screenHome {
			t.Fatalf("back twice: %d", d.screen)
		}
	}
	d = NewDashboard(testData())
	press(d, "5", "confirm")
	if d.screen != screenDoctor {
		t.Fatal("doctor needs no harness")
	}
}

func TestDashboardRightContinuesButNeverWrites(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "confirm", "toggle", "right")
	if d.screen != screenCompose {
		t.Fatalf("screen %d", d.screen)
	}
	press(d, "right")
	if d.screen != screenPlan || press(d, "right", "right") || d.Result().Action != ActionQuit {
		t.Fatal("right must stop at the plan")
	}
}

func TestDashboardHidesHarnessesThatAreNotInstalled(t *testing.T) {
	data := testData()
	data.Harnesses[1].Missing, data.Harnesses[1].Setup = true, "npm install -g second"
	first, second := data.Harnesses[0].Name, data.Harnesses[1].Name
	d := NewDashboard(data)
	d.open(screenHarness)
	view := text(d, 100, 30)
	if !strings.Contains(view, first) || strings.Contains(view, second) || !strings.Contains(view, "+ 1 not installed") {
		t.Fatalf("only installed harnesses are listed first:\n%s", view)
	}

	d.HandleKey("end")
	d.HandleKey("right")
	if d.screen != screenHarness || !strings.Contains(text(d, 100, 30), "Press space to show") {
		t.Fatalf("the last row explains itself:\n%s", text(d, 100, 30))
	}
	d.HandleKey("toggle")
	if view = text(d, 100, 30); !strings.Contains(view, "get it: npm install -g second") || strings.Contains(view, "+ 1") {
		t.Fatalf("space reveals the others with their setup:\n%s", view)
	}
	d.HandleKey("toggle")
	if got := d.on(groupHarnesses, false); !reflect.DeepEqual(got, []string{second}) {
		t.Fatalf("a missing harness can be chosen, got %v", got)
	}
}

func TestDashboardKeepsConfiguredAndShowsAllWhenNoneInstalled(t *testing.T) {
	data := testData()
	for i := range data.Harnesses {
		data.Harnesses[i].Missing = true
	}
	d := NewDashboard(data)
	d.open(screenHarness)
	if view := text(d, 100, 30); d.hidden() != 0 || !strings.Contains(view, "None was found") {
		t.Fatalf("with nothing installed every harness is listed:\n%s", view)
	}

	data.Initialized, data.Harnesses[1].Configured = true, true
	d = NewDashboard(data)
	if got := d.shown(); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("a configured harness stays visible, got %v", got)
	}
}
