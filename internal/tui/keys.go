package tui

import (
	"io"
	"time"
	"unicode/utf8"
)

// escapeWait separates a lone esc from the start of an escape sequence.
// Terminals may deliver an arrow key in several chunks, notably over ssh.
const escapeWait = 60 * time.Millisecond

// keyReader decodes keys from a terminal. One goroutine owns the input for
// the life of the process, so waiting can time out on every platform.
type keyReader struct {
	bytes   chan byte
	err     error // set before bytes is closed
	pending []byte
}

func newKeyReader(in io.Reader) *keyReader {
	k := &keyReader{bytes: make(chan byte, 256)}
	go func() {
		buf := make([]byte, 256)
		for {
			n, err := in.Read(buf)
			for _, b := range buf[:n] {
				k.bytes <- b
			}
			if err != nil {
				k.err = err
				close(k.bytes)
				return
			}
		}
	}()
	return k
}

func (k *keyReader) next() (byte, error) {
	if len(k.pending) > 0 {
		b := k.pending[0]
		k.pending = k.pending[1:]
		return b, nil
	}
	b, ok := <-k.bytes
	if !ok {
		return 0, k.err
	}
	return b, nil
}

// soon returns the next byte only if it arrives within escapeWait.
func (k *keyReader) soon() (byte, bool) {
	if len(k.pending) > 0 {
		b, _ := k.next()
		return b, true
	}
	timer := time.NewTimer(escapeWait)
	defer timer.Stop()
	select {
	case b, ok := <-k.bytes:
		return b, ok
	case <-timer.C:
		return 0, false
	}
}

// drain forgets keys typed while nothing was listening.
func (k *keyReader) drain() {
	k.pending = nil
	for {
		select {
		case _, ok := <-k.bytes:
			if !ok {
				return
			}
		default:
			return
		}
	}
}

// read returns a key name, a typed character, or "" for an unknown sequence.
func (k *keyReader) read() (string, error) {
	b, err := k.next()
	if err != nil {
		return "", err
	}
	switch {
	case b == 3:
		return "quit", nil
	case b == '\t':
		return "tab", nil
	case b == '\r' || b == '\n':
		return "confirm", nil
	case b == ' ':
		return "toggle", nil
	case b == 127 || b == 8:
		return "backspace", nil
	case b == 27:
		return k.escape(), nil
	case b < 32:
		return "", nil
	case b < utf8.RuneSelf:
		return string(rune(b)), nil
	}
	char := []byte{b}
	for !utf8.FullRune(char) {
		more, ok := k.soon()
		if !ok {
			return "", nil
		}
		char = append(char, more)
	}
	return string(char), nil
}

func (k *keyReader) escape() string {
	b, ok := k.soon()
	if !ok {
		return "esc"
	}
	if b != '[' && b != 'O' {
		// Not a sequence: esc was pressed, then something else.
		k.pending = append([]byte{b}, k.pending...)
		return "esc"
	}
	params := ""
	for len(params) < 16 {
		b, ok = k.soon()
		if !ok {
			return ""
		}
		if b >= 0x40 && b <= 0x7e {
			break
		}
		params += string(rune(b))
	}
	switch b {
	case 'A':
		return "up"
	case 'B':
		return "down"
	case 'C':
		return "right"
	case 'D':
		return "left"
	case 'H':
		return "home"
	case 'F':
		return "end"
	case 'Z':
		return "backtab"
	case '~':
		return map[string]string{"1": "home", "7": "home", "4": "end", "8": "end", "5": "pageup", "6": "pagedown"}[params]
	}
	return ""
}
