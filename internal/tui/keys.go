package tui

import (
	"bufio"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// escapeWait separates a lone esc from the start of an escape sequence.
// Terminals may deliver an arrow key in several chunks, notably over ssh.
const escapeWait = 60 * time.Millisecond

// keyReader decodes keys from a terminal. One goroutine owns the input for
// the life of the process, so waiting can time out on every platform.
type keyReader struct {
	buf     *bufio.Reader // set by ReadKey: decode without a goroutine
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
	if k.buf != nil {
		return k.buf.ReadByte()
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
	if k.buf != nil {
		if k.buf.Buffered() == 0 {
			return 0, false
		}
		b, err := k.buf.ReadByte()
		return b, err == nil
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
	if b == 27 {
		return k.escape(), nil
	}
	if b < utf8.RuneSelf {
		return asciiKey(b), nil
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

func asciiKey(b byte) string {
	switch b {
	case 3:
		return "quit"
	case '\t':
		return "tab"
	case '\r', '\n':
		return "confirm"
	case ' ':
		return "toggle"
	case 127, 8:
		return "backspace"
	case 27:
		return "esc"
	}
	if b < 32 {
		return ""
	}
	return string(rune(b))
}

// kittyKey decodes the keyboard protocol of Kitty, Ghostty and others:
// code;modifiers:event u.
func kittyKey(code string, modifiers int) string {
	n, err := strconv.Atoi(code)
	if err != nil || n <= 0 {
		return ""
	}
	const shift, ctrl = 1, 4
	switch {
	case modifiers&ctrl != 0:
		if n == 'c' {
			return "quit"
		}
		return ""
	case n == '\t' && modifiers&shift != 0:
		return "backtab"
	case n == 57414: // keypad enter
		return "confirm"
	case n < utf8.RuneSelf:
		return asciiKey(byte(n))
	case n >= 57344 && n <= 63743: // private use: other functional keys
		return ""
	}
	return string(rune(n))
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
	for len(params) < 32 {
		b, ok = k.soon()
		if !ok {
			return ""
		}
		if b >= 0x40 && b <= 0x7e {
			break
		}
		params += string(rune(b))
	}
	// Kitty style parameters are code;modifiers:event, with sub-fields.
	fields := strings.Split(params, ";")
	code, _, _ := strings.Cut(fields[0], ":")
	modifiers := 0
	if len(fields) > 1 {
		mods, event, _ := strings.Cut(fields[1], ":")
		if event == "3" {
			return "" // key release
		}
		if m, err := strconv.Atoi(mods); err == nil {
			modifiers = m - 1
		}
	}
	switch b {
	case 'u':
		return kittyKey(code, modifiers)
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
		return map[string]string{"1": "home", "7": "home", "4": "end", "8": "end", "5": "pageup", "6": "pagedown"}[code]
	}
	return ""
}
