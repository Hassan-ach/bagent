package tui

import (
	"bufio"
	"io"
	"os"

	"golang.org/x/term"
)

func MultiSelect(in *os.File, out io.Writer, title string, items []Item) ([]string, error) {
	return run(in, out, New(title, items))
}

// Run shows a selector that the caller keeps, so a later visit finds the same
// choices.
func Run(in *os.File, out io.Writer, s *Selector) ([]string, error) { return run(in, out, s) }

func SingleSelect(in *os.File, out io.Writer, title string, items []Item) (string, error) {
	return RunSingle(in, out, NewSingle(title, items))
}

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

	return selectLoop(bufio.NewReader(in), out, s)
}

func selectLoop(reader *bufio.Reader, out io.Writer, s *Selector) error {
	for {
		s.Render(out)
		key, err := ReadKey(reader)
		if err != nil {
			if err == io.EOF {
				return ErrAborted
			}
			return err
		}
		if key == "left" && s.Back {
			return ErrBack
		}
		if key == "right" && s.Next {
			return nil
		}
		if s.HandleKey(key) {
			if s.Aborted(key) {
				return ErrAborted
			}
			return nil
		}
	}
}

// ReadKey decodes one key for the pickers, where esc and ctrl-c both abort.
// It never reads ahead of r, so a typed prompt can follow on the same input.
func ReadKey(r *bufio.Reader) (string, error) {
	k := &keyReader{buf: r}
	key, err := k.read()
	if err != nil {
		return "", err
	}
	if len(k.pending) > 0 {
		return "", nil // alt and a key: not an abort
	}
	if key == "esc" || key == "quit" {
		return "abort", nil
	}
	return key, nil
}
