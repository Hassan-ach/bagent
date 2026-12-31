package tui

import (
	"bufio"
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

// RunDashboard draws d full screen until the user leaves, then restores the
// terminal. Nothing is written to the project: see Dashboard.Result.
func RunDashboard(in, out *os.File, d *Dashboard, t Theme) (Result, error) {
	state, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = term.Restore(int(in.Fd()), state) }()
	if _, err := io.WriteString(out, "\x1b[?1049h\x1b[?25l"); err != nil {
		return Result{}, err
	}
	defer func() { _, _ = io.WriteString(out, "\x1b[?25h\x1b[?1049l") }()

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

	reader := bufio.NewReader(in)
	for {
		mu.Lock()
		err := draw()
		mu.Unlock()
		if err != nil {
			return Result{}, err
		}
		key, err := readDashboardKey(reader)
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

// readDashboardKey refines ReadKey: the dashboard tells ctrl-c from esc, and
// uses tab and shift-tab.
func readDashboardKey(r *bufio.Reader) (string, error) {
	first, err := r.Peek(1)
	if err != nil {
		return "", err
	}
	switch first[0] {
	case 3:
		_, _ = r.Discard(1)
		return "quit", nil
	case '\t':
		_, _ = r.Discard(1)
		return "tab", nil
	case 27:
		if r.Buffered() < 3 {
			_, _ = r.Discard(r.Buffered())
			return "esc", nil
		}
		if seq, err := r.Peek(3); err == nil && seq[1] == '[' && seq[2] == 'Z' {
			_, _ = r.Discard(3)
			return "backtab", nil
		}
	}
	if first[0] >= 0x80 {
		ch, _, err := r.ReadRune()
		return string(ch), err
	}
	return ReadKey(r)
}
