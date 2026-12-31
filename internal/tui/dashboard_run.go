package tui

import (
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"golang.org/x/term"
)

// IsTerminal reports whether f is a real terminal (not merely a character
// device such as /dev/null).
func IsTerminal(f *os.File) bool { return term.IsTerminal(int(f.Fd())) }

// Session owns the terminal while the dashboard is used, across several runs.
type Session struct {
	in, out *os.File
	keys    *keyReader
}

func NewSession(in, out *os.File) *Session {
	return &Session{in: in, out: out, keys: newKeyReader(in)}
}

// Again waits for the user after an action and reports whether to reopen the
// dashboard.
func (s *Session) Again() (bool, error) {
	state, err := term.MakeRaw(int(s.in.Fd()))
	if err != nil {
		return false, err
	}
	defer func() { _ = term.Restore(int(s.in.Fd()), state) }()
	s.keys.drain()
	if _, err := io.WriteString(s.out, "\r\nenter  back to bagent    q  quit\r\n"); err != nil {
		return false, err
	}
	for {
		key, err := s.keys.read()
		if errors.Is(err, io.EOF) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		switch key {
		case "confirm", "esc", "backspace":
			return true, nil
		case "q", "quit":
			return false, nil
		}
	}
}

// Run draws d full screen until the user leaves, then restores the terminal.
// Nothing is written to the project: see Dashboard.Result.
func (s *Session) Run(d *Dashboard, t Theme) (Result, error) {
	in, out := s.in, s.out
	state, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = term.Restore(int(in.Fd()), state) }()
	// >0u asks for plain key codes, <u gives the previous mode back.
	if _, err := io.WriteString(out, "\x1b[?1049h\x1b[?25l\x1b[>0u"); err != nil {
		return Result{}, err
	}
	defer func() { _, _ = io.WriteString(out, "\x1b[<u\x1b[?25h\x1b[?1049l") }()

	var mu sync.Mutex
	width, height := 0, 0
	size := func() (int, int) {
		w, h, err := term.GetSize(int(out.Fd()))
		if err != nil || w <= 0 || h <= 0 {
			return 80, 24
		}
		return w, h
	}
	draw := func() error {
		width, height = size()
		_, err := io.WriteString(out, d.Frame(t, width, height))
		return err
	}

	// Polling the size keeps resizing portable: Windows has no SIGWINCH.
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		tick := time.NewTicker(150 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				mu.Lock()
				if w, h := size(); w != width || h != height {
					_ = draw()
				}
				mu.Unlock()
			}
		}
	}()
	defer func() { close(stop); wg.Wait() }()

	for {
		mu.Lock()
		err := draw()
		mu.Unlock()
		if err != nil {
			return Result{}, err
		}
		key, err := s.keys.read()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return Result{}, nil
			}
			return Result{}, err
		}
		mu.Lock()
		done := d.HandleKey(key)
		mu.Unlock()
		if done {
			return d.Result(), nil
		}
	}
}
