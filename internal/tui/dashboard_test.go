package tui

import (
	"bufio"
	"errors"
	"reflect"
	"strings"
	"testing"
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
		Selected: []string{"opencode"},
		Plan: func(ids []string) ([]PlanLine, error) {
			var out []PlanLine
			for _, id := range ids {
				out = append(out, PlanLine{Kind: "add", ID: id, Version: "0.1.0"})
			}
			return out, nil
		},
	}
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
	d := NewDashboard(testData())
	if got, want := d.NewIDs(), []string{"gamma", "alpha", "beta"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("NewIDs = %v, want %v", got, want)
	}
	if press(d, "3") {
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
	for _, keys := range [][]string{{"quit"}, {"esc"}, {"1", "q"}, {"3", "quit"}} {
		d := NewDashboard(testData())
		if !press(d, keys...) {
			t.Fatalf("%v should finish", keys)
		}
		if d.Result().Action != ActionQuit {
			t.Fatalf("%v returned %+v", keys, d.Result())
		}
	}
}

func TestDashboardComposeDropAndUndo(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "1", "right", "x") // alpha, beta, gamma: drops beta
	if got := d.NewIDs(); !reflect.DeepEqual(got, []string{"gamma", "alpha"}) {
		t.Fatalf("after drop: %v", got)
	}
	press(d, "u")
	if len(d.NewIDs()) != 3 {
		t.Fatalf("after undo: %v", d.NewIDs())
	}
	press(d, "home", "down", "down", "toggle") // go off
	if got := d.NewIDs(); !reflect.DeepEqual(got, []string{"gamma"}) {
		t.Fatalf("after unchecking go: %v", got)
	}
	press(d, "x")
	if len(d.NewIDs()) != 0 || !strings.Contains(text(d, 80, 24), "0 resources") {
		t.Fatalf("empty set: %v", d.NewIDs())
	}
	press(d, "left", "x", "confirm", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "Pick at least one resource") {
		t.Fatal("an empty first-run plan must not apply")
	}
}

func TestDashboardShowsHarnessGaps(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "1", "home", "down", "toggle")
	for _, size := range [][2]int{{80, 24}, {120, 40}} {
		got := text(d, size[0], size[1])
		for _, want := range []string{"cursor skips 1 (agents).", "(degraded)", ".opencode/skills/alpha", "canonical"} {
			if !strings.Contains(got, want) {
				t.Errorf("%v: missing %q in\n%s", size, want, got)
			}
		}
	}
	press(d, "right")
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
	press(d, "1", "toggle", "down", "down", "toggle", "x")
	if !d.choices[0].on || !d.choices[2].on || len(d.dropped) != 0 {
		t.Fatal("applied facets and installed resources cannot be removed here")
	}
	press(d, "3", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "Nothing new to write") {
		t.Fatal("nothing new must not apply")
	}
	// A new harness alone is worth an apply.
	press(d, "1", "home", "down", "toggle", "3")
	if !strings.Contains(text(d, 80, 24), "Render installed resources for cursor?") || !press(d, "confirm") {
		t.Fatalf("adding a harness must apply:\n%s", text(d, 80, 24))
	}
	if got := d.Result(); len(got.IDs) != 0 || !reflect.DeepEqual(got.Harnesses, []string{"opencode", "cursor"}) {
		t.Fatalf("Result = %+v", got)
	}
}

func TestDashboardCatalog(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "/", "d", "e", "l")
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
	press(d, "down", "pagedown", "up", "left")
	if strings.Contains(strings.Join(d.View(Theme{Color: true}, 120, 40), ""), "\x1b[31m") {
		t.Fatal("escape sequences from the catalog must be stripped")
	}
	press(d, "esc")
	if d.screen != screenHome {
		t.Fatal("second esc goes home")
	}
	// Marking a dropped resource brings it back.
	press(d, "1", "x", "2", "a", "l", "p", "h", "confirm")
	if !containsStr(d.NewIDs(), "alpha") {
		t.Fatalf("marked after drop: %v", d.NewIDs())
	}
}

func TestDashboardUsesRankedSearch(t *testing.T) {
	data := testData()
	data.Search = func(q string) []string { return []string{"gamma", "alpha"} }
	d := NewDashboard(data)
	press(d, "2", "x")
	if !reflect.DeepEqual(d.found, []string{"gamma", "alpha"}) {
		t.Fatalf("found %v", d.found)
	}
}

func TestDashboardPlanError(t *testing.T) {
	data := testData()
	data.Plan = func([]string) ([]PlanLine, error) { return nil, errors.New("dependency cycle") }
	d := NewDashboard(data)
	press(d, "3", "confirm")
	if d.Result().Action != ActionQuit || !strings.Contains(text(d, 80, 24), "dependency cycle") {
		t.Fatal("a broken plan must be shown and never applied")
	}
}

func TestDashboardDoctor(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "4", "confirm")
	if !strings.Contains(text(d, 80, 24), "not set up yet") {
		t.Fatal("doctor needs a project")
	}
	data := testData()
	data.Initialized = true
	var problems []Problem
	var failure error
	data.Check = func() ([]Problem, error) { return problems, failure }
	d = NewDashboard(data)
	press(d, "4", "confirm")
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
			press(d, "1", "end", "toggle")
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
				press(d, "tab")
			}
		}
	}
}

func TestDashboardTabsWrapAround(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "backtab")
	if d.screen != screenDoctor {
		t.Fatalf("screen %d", d.screen)
	}
	press(d, "tab", "down", "confirm")
	if d.screen != screenCatalog {
		t.Fatalf("menu opened screen %d", d.screen)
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

func TestReadDashboardKey(t *testing.T) {
	for in, want := range map[string]string{
		"\x03": "quit", "\t": "tab", "\x1b": "esc", "\x1b[Z": "backtab", "\x1b[A": "up", "\r": "confirm", "a": "a", "é": "é",
	} {
		got, err := readDashboardKey(bufio.NewReader(strings.NewReader(in)))
		if err != nil || got != want {
			t.Errorf("%q = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := readDashboardKey(bufio.NewReader(strings.NewReader(""))); err == nil {
		t.Error("EOF must surface")
	}
}
