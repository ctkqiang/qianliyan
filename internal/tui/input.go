package tui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

// Key is one decoded keypress. Named keys keep their canonical name ("up",
// "enter", "f1"); printable input carries Rune and leaves Name empty.
type Key struct {
	Name  string
	Rune  rune
	Ctrl  bool
	Alt   bool
	Shift bool
}

func (k Key) String() string {
	switch {
	case k.Name != "":
		return k.Name
	case k.Ctrl:
		return "ctrl+" + string(k.Rune)
	case k.Alt:
		return "alt+" + string(k.Rune)
	default:
		return string(k.Rune)
	}
}

// KeyReader decodes raw bytes into keys. A single goroutine owns stdin; the UI
// loop consumes a channel, which keeps blocking reads out of the render path.
type KeyReader struct {
	events chan Key
	done   chan struct{}
}

func NewKeyReader() *KeyReader {
	reader := &KeyReader{
		events: make(chan Key, 128),
		done:   make(chan struct{}),
	}
	go reader.loop()
	return reader
}

func (r *KeyReader) Events() <-chan Key { return r.events }

func (r *KeyReader) Close() {
	select {
	case <-r.done:
	default:
		close(r.done)
	}
}

func (r *KeyReader) send(key Key) bool {
	select {
	case <-r.done:
		return false
	case r.events <- key:
		return true
	}
}

func (r *KeyReader) loop() {
	defer close(r.events)
	reader := bufio.NewReaderSize(os.Stdin, 512)

	for {
		first, err := reader.ReadByte()
		if err != nil {
			return
		}

		switch first {
		case 0x1b:
			if !r.readEscape(reader) {
				return
			}
			continue
		case 0x09:
			r.send(Key{Name: "tab"})
			continue
		case 0x0d, 0x0a:
			r.send(Key{Name: "enter"})
			continue
		case 0x7f, 0x08:
			r.send(Key{Name: "backspace"})
			continue
		case 0x00:
			r.send(Key{Name: "ctrl+space", Ctrl: true, Rune: ' '})
			continue
		}

		if first < 0x20 {
			// Control byte: 0x03 is Ctrl-C, 0x04 Ctrl-D, 0x1a Ctrl-Z.
			r.send(Key{Ctrl: true, Rune: rune('a' + first - 1)})
			continue
		}

		if first < utf8.RuneSelf {
			r.send(Key{Rune: rune(first)})
			continue
		}

		r.readRune(reader, first)
	}
}

// readEscape distinguishes a bare Esc from CSI/SS3 sequences and Alt+key.
func (r *KeyReader) readEscape(reader *bufio.Reader) bool {
	second, ok := readByteWithin(reader, 25*time.Millisecond)
	if !ok {
		return r.send(Key{Name: "esc"})
	}

	switch second {
	case '[':
		return r.readCSI(reader)
	case 'O':
		third, ok := readByteWithin(reader, 25*time.Millisecond)
		if !ok {
			return r.send(Key{Name: "esc"})
		}
		name := ""
		switch third {
		case 'A':
			name = "up"
		case 'B':
			name = "down"
		case 'C':
			name = "right"
		case 'D':
			name = "left"
		case 'H':
			name = "home"
		case 'F':
			name = "end"
		case 'P':
			name = "f1"
		case 'Q':
			name = "f2"
		case 'R':
			name = "f3"
		case 'S':
			name = "f4"
		}
		if name == "" {
			name = "unknown"
		}
		return r.send(Key{Name: name})
	default:
		// Alt+printable.
		return r.send(Key{Rune: rune(second), Alt: true})
	}
}

func (r *KeyReader) readCSI(reader *bufio.Reader) bool {
	var params strings.Builder
	var final byte

	for {
		next, ok := readByteWithin(reader, 30*time.Millisecond)
		if !ok {
			return r.send(Key{Name: "esc"})
		}
		if next >= 0x40 && next <= 0x7e {
			final = next
			break
		}
		if params.Len() > 32 {
			return r.send(Key{Name: "unknown"})
		}
		params.WriteByte(next)
	}

	modifiers := parseModifiers(params.String())
	name := ""
	switch final {
	case 'A':
		name = "up"
	case 'B':
		name = "down"
	case 'C':
		name = "right"
	case 'D':
		name = "left"
	case 'H':
		name = "home"
	case 'F':
		name = "end"
	case 'Z':
		return r.send(Key{Name: "tab", Shift: true})
	case '~':
		switch strings.TrimSuffix(params.String(), ";") {
		case "1", "7":
			name = "home"
		case "2":
			name = "insert"
		case "3":
			name = "delete"
		case "4", "8":
			name = "end"
		case "5":
			name = "pgup"
		case "6":
			name = "pgdown"
		case "11":
			name = "f1"
		case "12":
			name = "f2"
		case "13":
			name = "f3"
		case "14":
			name = "f4"
		case "15":
			name = "f5"
		case "17":
			name = "f6"
		case "18":
			name = "f7"
		case "19":
			name = "f8"
		case "20":
			name = "f9"
		case "21":
			name = "f10"
		case "23":
			name = "f11"
		case "24":
			name = "f12"
		}
	}
	if name == "" {
		name = "unknown"
	}
	return r.send(Key{Name: name, Ctrl: modifiers.ctrl, Alt: modifiers.alt, Shift: modifiers.shift})
}

type modifierSet struct {
	ctrl, alt, shift bool
}

func parseModifiers(params string) modifierSet {
	parts := strings.Split(params, ";")
	if len(parts) < 2 {
		return modifierSet{}
	}
	value := 0
	for _, char := range strings.TrimSpace(parts[len(parts)-1]) {
		if char < '0' || char > '9' {
			return modifierSet{}
		}
		value = value*10 + int(char-'0')
	}
	if value <= 1 {
		return modifierSet{}
	}
	bits := value - 1
	return modifierSet{shift: bits&1 != 0, alt: bits&2 != 0, ctrl: bits&4 != 0}
}

func (r *KeyReader) readRune(reader *bufio.Reader, first byte) {
	width := 2
	switch {
	case first&0xF0 == 0xE0:
		width = 3
	case first&0xF8 == 0xF0:
		width = 4
	}
	buffer := []byte{first}
	for len(buffer) < width {
		next, ok := readByteWithin(reader, 20*time.Millisecond)
		if !ok {
			break
		}
		buffer = append(buffer, next)
	}
	char, _ := utf8.DecodeRune(buffer)
	if char == utf8.RuneError && len(buffer) == 1 {
		char = '?'
	}
	r.send(Key{Rune: char})
}

// readByteWithin polls the buffered reader. It is only called from the owner
// goroutine, so Buffered + ReadByte is race-free.
func readByteWithin(reader *bufio.Reader, timeout time.Duration) (byte, bool) {
	deadline := time.Now().Add(timeout)
	for {
		if reader.Buffered() > 0 {
			value, err := reader.ReadByte()
			return value, err == nil
		}
		if time.Now().After(deadline) {
			return 0, false
		}
		time.Sleep(time.Millisecond)
	}
}

func describeKey(key Key) string {
	if key.Name != "" {
		if key.Shift {
			return "shift+" + key.Name
		}
		return key.Name
	}
	if key.Ctrl {
		return fmt.Sprintf("ctrl+%c", key.Rune)
	}
	if key.Alt {
		return fmt.Sprintf("alt+%c", key.Rune)
	}
	return string(key.Rune)
}
