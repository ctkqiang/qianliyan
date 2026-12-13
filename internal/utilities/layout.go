package utilities

import (
	"os"
	"strings"
	"unicode/utf8"
)

// Layout primitives: the terminal width decides how much data fits, and the
// width of a rune decides how many columns it consumes. Both matter for a
// bilingual HUD and for CJK labels in inspection output.
//
// Unknown width (pipe, redirected file) returns 0 and means "never truncate".
// Losing data in a log is worse than an ugly log.

const (
	sizeCompact    = 64
	sizeWide       = 100
	fallbackWidth  = 80
	minUsefulWidth = 20
)

type Size int

const (
	SizeCompact Size = iota
	SizeNormal
	SizeWide
)

func stdoutIsTerminal() bool { return stdoutIsTTY() }

// ContentWidth resolves the usable column count: COLUMNS first, then ioctl.
func ContentWidth() int {
	if OutputCaptured() {
		return 0
	}
	if raw := strings.TrimSpace(os.Getenv("COLUMNS")); raw != "" {
		if width := atoiSafe(raw); width >= minUsefulWidth {
			return width
		}
	}
	return terminalWidth()
}

// LayoutWidth is the decorative budget; it never truncates data.
func LayoutWidth() int {
	if width := ContentWidth(); width > 0 {
		return width
	}
	return fallbackWidth
}

func SizeNow() Size {
	width := ContentWidth()
	switch {
	case width <= 0:
		return SizeNormal
	case width < sizeCompact:
		return SizeCompact
	case width < sizeWide:
		return SizeNormal
	default:
		return SizeWide
	}
}

// Width is the display width of a string, ignoring ANSI escapes and counting
// CJK/emoji as two columns.
func Width(text string) int {
	width := 0
	for _, char := range StripANSI(text) {
		width += runeWidth(char)
	}
	return width
}

// runeWidth is a compact wcwidth. It covers the ranges that actually appear in
// this project (ASCII, box drawing, CJK, emoji) instead of importing a table.
func runeWidth(char rune) int {
	switch {
	case char == 0:
		return 0
	case char < 32 || (char >= 0x7f && char < 0xa0):
		return 0
	case char >= 0x0300 && char <= 0x036f: // combining marks
		return 0
	case char >= 0x1100 && char <= 0x115f: // Hangul Jamo
		return 2
	case char >= 0x2e80 && char <= 0x303e: // CJK radicals, punctuation
		return 2
	case char >= 0x3041 && char <= 0x33ff: // kana, CJK compatibility
		return 2
	case char >= 0x3400 && char <= 0x4dbf: // CJK ext A
		return 2
	case char >= 0x4e00 && char <= 0x9fff: // CJK unified
		return 2
	case char >= 0xa000 && char <= 0xa4cf:
		return 2
	case char >= 0xac00 && char <= 0xd7a3: // Hangul syllables
		return 2
	case char >= 0xf900 && char <= 0xfaff:
		return 2
	case char >= 0xfe30 && char <= 0xfe4f:
		return 2
	case char >= 0xff00 && char <= 0xff60: // fullwidth forms
		return 2
	case char >= 0xffe0 && char <= 0xffe6:
		return 2
	case char >= 0x1f300 && char <= 0x1f64f: // emoji
		return 2
	case char >= 0x1f900 && char <= 0x1f9ff:
		return 2
	case char >= 0x1f680 && char <= 0x1f6ff:
		return 2
	case char >= 0x1fa70 && char <= 0x1faff:
		return 2
	}
	if !utf8.ValidRune(char) {
		return 0
	}
	return 1
}

// Ellipsis truncates in the middle: URLs and paths carry meaning at both ends.
func Ellipsis(text string, limit int) string {
	if limit <= 0 || Width(text) <= limit {
		return text
	}
	if limit == 1 {
		return "…"
	}
	budget := limit - 1
	headBudget := budget / 2
	tailBudget := budget - headBudget
	return takeWidth(text, headBudget) + "…" + takeTailWidth(text, tailBudget)
}

// PadRight pads to a display width; already-wide strings are returned as-is.
func PadRight(text string, width int) string {
	if padding := width - Width(text); padding > 0 {
		return text + strings.Repeat(" ", padding)
	}
	return text
}

func PadLeft(text string, width int) string {
	if padding := width - Width(text); padding > 0 {
		return strings.Repeat(" ", padding) + text
	}
	return text
}

// Wrap breaks text on spaces, hard-wraps long tokens, and preserves explicit
// newlines.
func Wrap(text string, limit int) []string {
	if limit <= 0 {
		return []string{text}
	}
	lines := make([]string, 0, 2)
	for _, paragraph := range strings.Split(text, "\n") {
		current := strings.Builder{}
		flush := func() {
			if current.Len() > 0 {
				lines = append(lines, current.String())
				current.Reset()
			}
		}
		for _, word := range strings.Fields(paragraph) {
			wordWidth := Width(word)
			if wordWidth > limit {
				flush()
				lines = append(lines, hardWrap(word, limit)...)
				continue
			}
			if current.Len() == 0 {
				current.WriteString(word)
				continue
			}
			if Width(current.String())+1+wordWidth > limit {
				flush()
				current.WriteString(word)
				continue
			}
			current.WriteString(" ")
			current.WriteString(word)
		}
		flush()
		if strings.TrimSpace(paragraph) == "" {
			lines = append(lines, "")
		}
	}
	return lines
}

// Truncate clips a string to a display width, adding an ellipsis when clipped.
func Truncate(text string, limit int) string {
	if limit <= 0 || Width(text) <= limit {
		return text
	}
	if limit <= 1 {
		return "…"
	}
	return takeWidth(text, limit-1) + "…"
}

func takeWidth(text string, limit int) string {
	width := 0
	end := 0
	for index, char := range text {
		charWidth := runeWidth(char)
		if width+charWidth > limit {
			return text[:index]
		}
		width += charWidth
		end = index + len(string(char))
	}
	return text[:end]
}

func takeTailWidth(text string, limit int) string {
	runes := []rune(text)
	width := 0
	start := len(runes)
	for index := len(runes) - 1; index >= 0; index-- {
		charWidth := runeWidth(runes[index])
		if width+charWidth > limit {
			break
		}
		width += charWidth
		start = index
	}
	return string(runes[start:])
}

func hardWrap(word string, limit int) []string {
	lines := make([]string, 0, 2)
	current := make([]rune, 0, limit)
	width := 0
	for _, char := range word {
		charWidth := runeWidth(char)
		if width+charWidth > limit && len(current) > 0 {
			lines = append(lines, string(current))
			current = current[:0]
			width = 0
		}
		current = append(current, char)
		width += charWidth
	}
	if len(current) > 0 {
		lines = append(lines, string(current))
	}
	return lines
}

func atoiSafe(value string) int {
	number := 0
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0
		}
		number = number*10 + int(char-'0')
		if number > 100000 {
			return 0
		}
	}
	return number
}
