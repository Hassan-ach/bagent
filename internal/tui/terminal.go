package tui

import (
	"bufio"
	"io"
	"os"

	"golang.org/x/term"
)

// MultiSelect runs a checkbox list on a real terminal and returns the checked
// IDs. Users scroll with arrows, toggle with space, filter by typing, confirm
// with enter and cancel with q or ctrl-c.
func MultiSelect(in *os.File, out io.Writer, title string, items []Item) ([]string, error) {
	return run(in, out, New(title, items))
}

// SingleSelect runs a single-choice list and returns the chosen ID.
func SingleSelect(in *os.File, out io.Writer, title string, items []Item) (string, error) {
	return RunSingle(in, out, NewSingle(title, items))
}

// RunSingle runs a prepared single-choice selector and returns the chosen ID.
// Callers use it to customise Prompt, Controls, or Height before drawing.
func RunSingle(in *os.File, out io.Writer, s *Selector) (string, error) {
	if err := runSelector(in, out, s); err != nil {
		return "", err
	}
	selected := s.Selected()
	if len(selected) == 0 {
		return "", ErrAborted
	}
	return selected[0], nil
}

func run(in *os.File, out io.Writer, s *Selector) ([]string, error) {
	if err := runSelector(in, out, s); err != nil {
		return nil, err
	}
	return s.Selected(), nil
}

func runSelector(in *os.File, out io.Writer, s *Selector) error {
	fd := int(in.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}
	defer func() { _ = term.Restore(fd, state) }()
	if _, err := io.WriteString(out, "\x1b[?25l"); err != nil {
		return err
	}
	defer func() { _, _ = io.WriteString(out, "\x1b[?25h") }()

	reader := bufio.NewReader(in)
	for {
		s.Render(out)
		key, err := ReadKey(reader)
		if err != nil {
			if err == io.EOF {
				return ErrAborted
			}
			return err
		}
		if s.HandleKey(key) {
			if s.Aborted(key) {
				return ErrAborted
			}
			return nil
		}
	}
}

// ReadKey translates raw terminal bytes into selector tokens.
func ReadKey(r *bufio.Reader) (string, error) {
	b, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	switch b {
	case 3: // ctrl-c
		return "abort", nil
	case 13, 10:
		return "confirm", nil
	case ' ':
		return "toggle", nil
	case 127, 8:
		return "backspace", nil
	case 27:
		return readEscape(r)
	default:
		return string(rune(b)), nil
	}
}

func readEscape(r *bufio.Reader) (string, error) {
	if r.Buffered() < 2 {
		// A lone escape key: treat as abort. Arrow keys arrive as one burst.
		return "abort", nil
	}
	first, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	if first != '[' && first != 'O' {
		return "", nil
	}
	second, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	switch second {
	case 'A':
		return "up", nil
	case 'B':
		return "down", nil
	case 'C':
		return "right", nil
	case 'D':
		return "left", nil
	case '5':
		// page up is ESC [ 5 ~
		if tilde, _ := r.ReadByte(); tilde == '~' {
			return "pageup", nil
		}
		return "", nil
	case '6':
		if tilde, _ := r.ReadByte(); tilde == '~' {
			return "pagedown", nil
		}
		return "", nil
	case 'H':
		return "home", nil
	case 'F':
		return "end", nil
	default:
		return "", nil
	}
}
