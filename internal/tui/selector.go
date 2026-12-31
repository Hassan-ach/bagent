package tui

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/Hassan-ach/bagent/internal/search"
)

var ErrAborted = errors.New("selection aborted")

// ErrBack is returned when the user asks for the previous step.
var ErrBack = errors.New("previous step requested")

type Item struct {
	ID       string
	Label    string
	Search   string // extra text matched by the filter but never displayed
	Selected bool
}

type Selector struct {
	Title  string
	Items  []Item
	Height int
	Single bool
	Hint   string

	Prompt string

	Controls string

	// Back lets the left arrow return ErrBack; Next lets the right arrow
	// confirm. Leave Next off wherever confirming writes files.
	Back, Next bool

	filter string
	cursor int
}

func New(title string, items []Item) *Selector {
	return &Selector{Title: title, Items: items, Height: 15}
}

func NewSingle(title string, items []Item) *Selector {
	return &Selector{Title: title, Items: items, Height: 15, Single: true}
}

func (s *Selector) Filter() string { return s.filter }

func (s *Selector) SetFilter(q string) {
	s.filter = q
	s.cursor = 0
}

func (s *Selector) Cursor() int { return s.cursor }

func (s *Selector) Visible() []int {
	out := make([]int, 0, len(s.Items))
	for i, item := range s.Items {
		if s.filter == "" || search.Match(s.filter, item.ID, item.Label, item.Search) {
			out = append(out, i)
		}
	}
	return out
}

func (s *Selector) Selected() []string {
	if s.Single {
		visible := s.Visible()
		if len(visible) == 0 {
			return nil
		}
		return []string{s.Items[visible[clamp(s.cursor, 0, len(visible)-1)]].ID}
	}
	out := []string{}
	for _, item := range s.Items {
		if item.Selected {
			out = append(out, item.ID)
		}
	}
	return out
}

func (s *Selector) CountSelected() int {
	n := 0
	for _, item := range s.Items {
		if item.Selected {
			n++
		}
	}
	return n
}

func (s *Selector) HandleKey(key string) (done bool) {
	visible := s.Visible()
	switch key {
	case "up":
		s.cursor--
	case "down":
		s.cursor++
	case "pageup":
		s.cursor -= s.height()
	case "pagedown":
		s.cursor += s.height()
	case "home":
		s.cursor = 0
	case "end":
		s.cursor = len(visible) - 1
	case "toggle":
		if !s.Single && len(visible) > 0 {
			i := visible[clamp(s.cursor, 0, len(visible)-1)]
			s.Items[i].Selected = !s.Items[i].Selected
		}
	case "backspace":
		if s.filter != "" {
			runes := []rune(s.filter)
			s.filter = string(runes[:len(runes)-1])
			s.cursor = 0
		}
	case "confirm":
		return true
	case "abort":
		return true
	default:
		// Named keys such as "left" are not text.
		if utf8.RuneCountInString(key) == 1 && key[0] >= 0x20 && key != "\x7f" {
			s.filter += key
			s.cursor = 0
		}
	}
	s.cursor = clamp(s.cursor, 0, max(0, len(s.Visible())-1))
	return false
}

func (s *Selector) Aborted(key string) bool { return key == "abort" }

func (s *Selector) height() int {
	if s.Height <= 0 {
		return 15
	}
	return s.Height
}

func (s *Selector) Render(w io.Writer) {
	visible := s.Visible()
	var b strings.Builder
	b.WriteString("\x1b[2J\x1b[H")
	fmt.Fprintf(&b, "%s\n", s.Title)
	if s.Hint != "" {
		fmt.Fprintf(&b, "%s\n", s.Hint)
	}
	switch {
	case s.Prompt != "":
		fmt.Fprintf(&b, "%s%s█  (%d match)\n", s.Prompt, s.filter, len(visible))
	case s.filter != "":
		fmt.Fprintf(&b, "filter: %s  (%d match)\n", s.filter, len(visible))
	case s.Single:
		fmt.Fprintf(&b, "%d option(s)\n", len(visible))
	default:
		fmt.Fprintf(&b, "%d selected of %d\n", s.CountSelected(), len(s.Items))
	}
	if s.Controls != "" {
		fmt.Fprintf(&b, "%s\n\n", s.Controls)
	} else {
		steps := ""
		if s.Back {
			steps += " · ← back"
		}
		if s.Next {
			steps += " · → next"
		}
		action := "toggle"
		if s.Single {
			action = "select"
		}
		fmt.Fprintf(&b, "↑/↓ move · space %s · enter confirm%s · esc cancel\n\n", action, steps)
	}
	if len(visible) == 0 {
		b.WriteString("  (no match)\n")
		_, _ = io.WriteString(w, strings.ReplaceAll(b.String(), "\n", "\r\n"))
		return
	}
	h := s.height()
	start := clamp(s.cursor-h/2, 0, max(0, len(visible)-h))
	end := min(len(visible), start+h)
	if start > 0 {
		fmt.Fprintf(&b, "  … %d above\n", start)
	}
	for i := start; i < end; i++ {
		item := s.Items[visible[i]]
		cursor := "  "
		if i == clamp(s.cursor, 0, len(visible)-1) {
			cursor = "> "
		}
		box := " "
		if s.Single {
			box = "•"
		} else if item.Selected {
			box = "x"
		}
		fmt.Fprintf(&b, "%s[%s] %s\n", cursor, box, item.Label)
	}
	if end < len(visible) {
		fmt.Fprintf(&b, "  … %d below\n", len(visible)-end)
	}
	_, _ = io.WriteString(w, strings.ReplaceAll(b.String(), "\n", "\r\n"))
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func StripANSI(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'H' && s[i] != 'm' && s[i] != 'J' {
				i++
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
