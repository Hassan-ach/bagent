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

	size := func() (int, int) {
		w, h, err := term.GetSize(int(out.Fd()))
		if err != nil || w <= 0 || h <= 0 {
			return 80, 24
		}
		return w, h
	}
	write := func(frame string) error {
		if frame == "" {
			return nil
		}
		_, err := io.WriteString(out, frame)
		return err
	}
	var mu sync.Mutex
	p := &player{enabled: DetectMotion(t), theme: t}
	// show must be called with mu held.
	show := func(key string) error {
		w, h := size()
		p.show(d, key, w, h, time.Now())
		if p.effect != effectNone {
			frame, _ := p.next(time.Now())
			return write(frame)
		}
		return write(p.settled())
	}

	// One goroutine animates and polls the size: Windows has no SIGWINCH.
	stop, wake := make(chan struct{}), make(chan struct{}, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		timer := time.NewTimer(frameTime)
		defer timer.Stop()
		for {
			select {
			case <-stop:
				return
			case <-wake:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(frameTime)
				continue
			case <-timer.C:
			}
			mu.Lock()
			if w, h := size(); w != p.width || h != p.height {
				_ = show("")
			}
			frame, wait := p.next(time.Now())
			_ = write(frame)
			mu.Unlock()
			timer.Reset(wait)
		}
	}()
	defer func() { close(stop); wg.Wait() }()

	mu.Lock()
	err = show("")
	mu.Unlock()
	for err == nil {
		var key string
		if key, err = s.keys.read(); err != nil {
			break
		}
		mu.Lock()
		if d.HandleKey(key) {
			mu.Unlock()
			return d.Result(), nil
		}
		err = show(key)
		mu.Unlock()
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	if errors.Is(err, io.EOF) {
		return Result{}, nil
	}
	return Result{}, err
}
