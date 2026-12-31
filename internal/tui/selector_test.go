package tui

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func items(n int) []Item {
	out := make([]Item, n)
	for i := range out {
		out[i] = Item{ID: string(rune('a' + i)), Label: string(rune('a' + i))}
	}
	return out
}

func TestVisibleAndFilter(t *testing.T) {
	s := New("pick", []Item{{ID: "go", Label: "Go"}, {ID: "rust", Label: "Rust"}, {ID: "golang", Label: "Golang"}})
	if len(s.Visible()) != 3 {
		t.Fatalf("visible = %v", s.Visible())
	}
	s.HandleKey("g")
	s.HandleKey("o")
	if got := s.Visible(); len(got) != 2 || got[0] != 0 || got[1] != 2 {
		t.Fatalf("filtered = %v", got)
	}
	s.HandleKey("backspace")
	if s.Filter() != "g" {
		t.Fatalf("filter = %q", s.Filter())
	}
}

func TestSetFilterSeedsAndResets(t *testing.T) {
	s := NewSingle("pick", []Item{{ID: "alpha", Label: "alpha"}, {ID: "beta", Label: "beta"}})
	s.HandleKey("down")
	s.SetFilter("bet")
	if s.Filter() != "bet" || s.Cursor() != 0 {
		t.Fatalf("filter=%q cursor=%d", s.Filter(), s.Cursor())
	}
	if got := s.Visible(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("visible = %v", got)
	}
}

func TestCursorNavigation(t *testing.T) {
	s := New("pick", items(30))
	s.HandleKey("down")
	s.HandleKey("down")
	if s.Cursor() != 2 {
		t.Fatalf("cursor = %d", s.Cursor())
	}
	s.HandleKey("up")
	if s.Cursor() != 1 {
		t.Fatalf("cursor = %d", s.Cursor())
	}
	for i := 0; i < 100; i++ {
		s.HandleKey("down")
	}
	if s.Cursor() != 29 {
		t.Fatalf("cursor should clamp at the end: %d", s.Cursor())
	}
	s.HandleKey("home")
	if s.Cursor() != 0 {
		t.Fatalf("home cursor = %d", s.Cursor())
	}
	s.HandleKey("end")
	if s.Cursor() != 29 {
		t.Fatalf("end cursor = %d", s.Cursor())
	}
	s.HandleKey("pageup")
	if s.Cursor() != 14 {
		t.Fatalf("pageup cursor = %d", s.Cursor())
	}
}

func TestToggleAndSelectedOrder(t *testing.T) {
	s := New("pick", []Item{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}})
	s.HandleKey("down")
	s.HandleKey("toggle")
	s.HandleKey("down")
	s.HandleKey("toggle")
	if got := strings.Join(s.Selected(), ","); got != "b,c" {
		t.Fatalf("selected = %q", got)
	}
	s.HandleKey("toggle")
	if got := strings.Join(s.Selected(), ","); got != "b" {
		t.Fatalf("selected = %q", got)
	}
	if s.CountSelected() != 1 {
		t.Fatalf("count = %d", s.CountSelected())
	}
}

func TestToggleAfterFilterUsesVisibleIndex(t *testing.T) {
	s := New("pick", []Item{{ID: "alpha", Label: "alpha"}, {ID: "beta", Label: "beta"}, {ID: "gamma", Label: "gamma"}})
	for _, k := range []string{"g", "a"} {
		s.HandleKey(k)
	}
	if got := s.Visible(); len(got) != 1 || got[0] != 2 {
		t.Fatalf("visible = %v", got)
	}
	s.HandleKey("toggle")
	if got := strings.Join(s.Selected(), ","); got != "gamma" {
		t.Fatalf("selected = %q", got)
	}
}

func TestSingleMode(t *testing.T) {
	s := NewSingle("pick", []Item{{ID: "preview", Label: "Preview"}, {ID: "write", Label: "Write"}})
	s.HandleKey("down")
	s.HandleKey("toggle")
	if got := strings.Join(s.Selected(), ","); got != "write" {
		t.Fatalf("selected = %q", got)
	}
	if done := s.HandleKey("confirm"); !done {
		t.Fatal("confirm should finish")
	}
}

func TestConfirmAndAbort(t *testing.T) {
	s := New("pick", items(3))
	if done := s.HandleKey("confirm"); !done {
		t.Fatal("confirm should finish")
	}
	if done := s.HandleKey("abort"); !done || !s.Aborted("abort") {
		t.Fatal("abort should finish and be reported")
	}
	if s.Aborted("confirm") {
		t.Fatal("confirm is not an abort")
	}
}

func TestRenderScrollingWindow(t *testing.T) {
	s := New("Languages", items(40))
	s.Height = 10
	var buf bytes.Buffer
	s.Render(&buf)
	frame := StripANSI(buf.String())
	if strings.Contains(frame, "a\n") && strings.Contains(frame, "z\n") {
		t.Fatalf("window should not show everything:\n%s", frame)
	}
	if !strings.Contains(frame, "below") {
		t.Fatalf("expected a below indicator:\n%s", frame)
	}
	s.HandleKey("end")
	buf.Reset()
	s.Render(&buf)
	frame = StripANSI(buf.String())
	if !strings.Contains(frame, "above") {
		t.Fatalf("expected an above indicator at the end:\n%s", frame)
	}
	if !strings.Contains(frame, "10 selected") && !strings.Contains(frame, "0 selected of 40") {
		t.Fatalf("expected a counter:\n%s", frame)
	}
}

func TestRenderFilterAndEmpty(t *testing.T) {
	s := New("Pick", items(2))
	s.HandleKey("z")
	var buf bytes.Buffer
	s.Render(&buf)
	frame := StripANSI(buf.String())
	if !strings.Contains(frame, "filter: z") || !strings.Contains(frame, "(no match)") {
		t.Fatalf("frame:\n%s", frame)
	}
	s2 := NewSingle("Pick", items(2))
	buf.Reset()
	s2.Render(&buf)
	if !strings.Contains(StripANSI(buf.String()), "space select") {
		t.Fatalf("single-mode hint missing:\n%s", buf.String())
	}
}

func TestSearchMetadataAndPrompt(t *testing.T) {
	s := NewSingle("Search", []Item{
		{ID: "alpha", Label: "alpha", Search: "Alpha Skill does zebra things"},
		{ID: "beta", Label: "beta"},
	})
	s.Prompt = "search> "
	s.Controls = "type to filter"
	for _, k := range []string{"z", "e"} {
		s.HandleKey(k)
	}
	visible := s.Visible()
	if len(visible) != 1 || visible[0] != 0 {
		t.Fatalf("visible = %v, want [0]", visible)
	}
	var buf bytes.Buffer
	s.Render(&buf)
	frame := StripANSI(buf.String())
	if !strings.Contains(frame, "search> ze") || !strings.Contains(frame, "(1 match)") {
		t.Fatalf("prompt frame:\n%s", frame)
	}
	if !strings.Contains(frame, "type to filter") {
		t.Fatalf("custom controls missing:\n%s", frame)
	}
}

func TestRenderUsesCarriageReturns(t *testing.T) {
	s := New("Pick", items(3))
	var buf bytes.Buffer
	s.Render(&buf)
	frame := buf.String()
	for i, r := range frame {
		if r == '\n' && (i == 0 || frame[i-1] != '\r') {
			t.Fatalf("bare newline at %d would break raw-mode layout: %q", i, frame)
		}
	}
}

func TestPickerLeftAndRight(t *testing.T) {
	run := func(s *Selector, input string) error {
		return selectLoop(bufio.NewReader(strings.NewReader(input)), io.Discard, s)
	}
	items := func() []Item { return []Item{{ID: "go", Label: "go"}, {ID: "rust", Label: "rust"}} }
	s := New("t", items())
	s.Back, s.Next = true, true
	if err := run(s, "\x1b[B \x1b[D"); !errors.Is(err, ErrBack) || len(s.Selected()) != 1 {
		t.Fatalf("left = %v, kept %v", err, s.Selected())
	}
	if err := run(s, "\x1b[1;1:1C"); err != nil {
		t.Fatalf("right = %v", err)
	}
	var b strings.Builder
	s.Render(&b)
	if !strings.Contains(b.String(), "← back · → next") {
		t.Fatalf("missing hint: %q", b.String())
	}
	// Where they mean nothing, arrows and tab must not be typed as text.
	s = NewSingle("t", items())
	if err := run(s, "\x1b[D\x1b[C\tr\x1b"); !errors.Is(err, ErrAborted) || s.Filter() != "r" {
		t.Fatalf("err %v, filter %q", err, s.Filter())
	}
	if err := run(s, "\x03"); !errors.Is(err, ErrAborted) {
		t.Fatalf("ctrl-c = %v", err)
	}
	if err := run(s, "\x1bq"); !errors.Is(err, ErrAborted) || s.Filter() != "r" {
		t.Fatalf("alt-q then end of input = %v", err)
	}
}
