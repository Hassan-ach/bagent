package tui

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestProfileFromBaseAndCatalog(t *testing.T) {
	d := NewDashboard(testData()) // needs no harness
	press(d, "6", "confirm", "confirm", "toggle", "right")
	if d.draft.step != profileResources || !strings.Contains(text(d, 120, 40), "2 from the base, 0 added") {
		t.Fatalf("step %d\n%s", d.draft.step, text(d, 120, 40))
	}
	// alpha comes from the base and cannot be added twice; delta can.
	press(d, "confirm", "d", "e", "l", "t", "confirm", "right")
	press(d, "M", "y", "toggle", "2", "confirm", "q", "confirm")
	want := NewProfile{ID: "my-2", Name: "My 2", Description: "q", Extends: []string{"core"}, Resources: []string{"delta"}}
	if got := d.Result(); got.Action != ActionProfile || !reflect.DeepEqual(got.Profile, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestProfileOpenExistingAsBase(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "6", "confirm", "down", "down", "confirm")
	if !reflect.DeepEqual(d.baseIDs(), []string{"team"}) {
		t.Fatalf("bases %v", d.baseIDs())
	}
	press(d, "toggle", "right", "right")
	if d.draft.step != profileResources || d.draft.notice == "" {
		t.Fatal("an empty profile must not go on")
	}
}

func TestProfileNameIsChecked(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "6", "confirm", "down", "confirm", "right", "right")
	if press(d, "confirm") || d.draft.notice != "Type a name." {
		t.Fatalf("notice %q", d.draft.notice)
	}
	press(d, "C", "O", "R", "E", "confirm")
	if press(d, "confirm") || !strings.Contains(text(d, 80, 24), "already exists") {
		t.Fatal("existing profiles must not be replaced")
	}
	for name, want := range map[string]string{"../../etc/passwd": "etc-passwd", "  Go & API  ": "go-api", "\u0645\u0644\u0641": "", "a--b": "a-b"} {
		if got := slug(name); got != want {
			t.Errorf("slug(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestProfileBackKeepsTheDraft(t *testing.T) {
	d := NewDashboard(testData())
	press(d, "6", "confirm", "confirm", "toggle", "right", "d", "right", "x")
	for want := profileResources; want >= profileList; want-- {
		press(d, "left")
		if d.screen != screenProfiles || d.draft.step != want {
			t.Fatalf("step %d, want %d", d.draft.step, want)
		}
	}
	if d.draft.fields[0] != "x" || len(d.baseIDs()) != 1 || !strings.Contains(text(d, 80, 24), "Continue the new profile") {
		t.Fatal("the draft was lost")
	}
	press(d, "left")
	if d.screen != screenHome {
		t.Fatalf("screen %d", d.screen)
	}
}

func TestProfileWithoutOthersAndWithErrors(t *testing.T) {
	data := testData()
	data.Profiles = nil
	d := NewDashboard(data)
	press(d, "6", "confirm", "confirm")
	if d.draft.step != profileResources {
		t.Fatalf("no base to offer, step %d", d.draft.step)
	}
	press(d, "left")
	if d.draft.step != profileList {
		t.Fatalf("back to %d", d.draft.step)
	}
	data.ProfilesErr = errors.New("bad yaml")
	d = NewDashboard(data)
	press(d, "6", "confirm", "confirm", "right")
	if d.draft.step != profileList || !strings.Contains(text(d, 80, 24), "bad yaml") {
		t.Fatal("broken profiles must be explained")
	}
}

func TestProfileScreensFit(t *testing.T) {
	data := testData()
	long := strings.Repeat("long-", 30)
	for i := 0; i < 60; i++ {
		data.Profiles = append(data.Profiles, Profile{ID: long, Name: long, Description: strings.Repeat("words ", 80), Extends: []string{long}, IDs: strings.Fields(strings.Repeat("alpha ", 80))})
	}
	for _, theme := range []Theme{{Color: true}, {}} {
		for _, size := range [][2]int{{60, 18}, {80, 24}, {120, 40}} {
			d := NewDashboard(data)
			press(d, "6", "confirm", "end")
			for step := 0; step < 4; step++ {
				lines := d.View(theme, size[0], size[1])
				if d.draft.step != step || len(lines) != size[1] {
					t.Fatalf("%v: step %d of %d, %d lines", size, d.draft.step, step, len(lines))
				}
				for _, l := range lines {
					if cells(l) > size[0] {
						t.Errorf("%v step %d: %d cells", size, step, cells(l))
					}
				}
				press(d, "right")
			}
		}
	}
}
