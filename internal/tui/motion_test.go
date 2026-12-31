package tui

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMotionPicksEffects(t *testing.T) {
	now := time.Unix(0, 0)
	d := ready()
	p := &player{enabled: true, theme: Theme{Color: true}}
	step := func(key string) effect {
		if key != "" {
			d.HandleKey(key)
		}
		p.show(d, key, 100, 30, now)
		return p.effect
	}
	for _, c := range []struct {
		key  string
		want effect
		dir  int
	}{
		{"", effectIntro, 1}, {"down", effectNone, 1}, {"up", effectNone, 1}, {"confirm", effectSlide, 1},
		{"toggle", effectSweep, 1}, {"down", effectNone, 1}, {"right", effectSlide, 1}, {"left", effectSlide, -1},
	} {
		if got := step(c.key); got != c.want || p.dir != c.dir {
			t.Errorf("%q: effect %d dir %d, want %d dir %d", c.key, got, p.dir, c.want, c.dir)
		}
	}
	p.show(d, "", 80, 24, now)
	if p.effect != effectNone {
		t.Error("resizing must not animate")
	}
	p.show(d, "", 20, 5, now)
	if p.effect != effectNone {
		t.Error("the size message must not animate")
	}
}

func TestMotionFramesFitAndSettle(t *testing.T) {
	for _, size := range [][2]int{{60, 18}, {80, 24}, {200, 60}} {
		now := time.Unix(0, 0)
		d := ready()
		p := &player{enabled: true, theme: Theme{Color: true}}
		for _, key := range []string{"", "confirm", "toggle", "right", "left", "left"} {
			if key != "" {
				d.HandleKey(key)
			}
			p.show(d, key, size[0], size[1], now)
			for e := 0.0; e < 1; e += 0.07 {
				for _, l := range p.blend(e) {
					if cells(l) > size[0] {
						t.Fatalf("%v %q: %d cells", size, key, cells(l))
					}
				}
			}
			for i := 0; p.effect != effectNone; i++ {
				if i > 60 {
					t.Fatal("effect never ends")
				}
				now = now.Add(frameTime)
				p.next(now)
			}
			if !reflect.DeepEqual(p.painted, d.View(p.theme, size[0], size[1])) {
				t.Fatalf("%q did not settle on the real frame", key)
			}
		}
		// The idle logo glints after a rest, then stops again.
		if frame, _ := p.next(now.Add(pulseRest)); p.effect != effectPulse || strings.Contains(frame, "\x1b[J") {
			t.Fatal("expected the idle glint")
		}
	}
}

func TestMotionOff(t *testing.T) {
	t.Setenv("BAGENT_NO_MOTION", "1")
	if DetectMotion(Theme{Color: true}) {
		t.Fatal("BAGENT_NO_MOTION must win")
	}
	t.Setenv("BAGENT_NO_MOTION", "")
	if !DetectMotion(Theme{Color: true}) || DetectMotion(Theme{}) {
		t.Fatal("motion follows colour")
	}
	d := ready()
	p := &player{theme: Theme{Color: true}}
	for _, key := range []string{"", "confirm", "toggle"} {
		d.HandleKey(key)
		p.show(d, key, 80, 24, time.Unix(0, 0))
		if frame, _ := p.next(time.Unix(100, 0)); p.effect != effectNone || frame != "" {
			t.Fatalf("%q animated", key)
		}
	}
}

func TestCellsRoundTrip(t *testing.T) {
	theme := Theme{Color: true}
	in := []string{theme.fg(183, "é█") + " x" + theme.block(183, " b "), ""}
	for i, row := range parseCells(in, 20) {
		if got := renderCells(row); got != in[i] {
			t.Errorf("got %q, want %q", got, in[i])
		}
	}
	if got := tint("1;38;5;183", ground, 1); got != "1;38;5;233" {
		t.Errorf("tint = %q", got)
	}
}
