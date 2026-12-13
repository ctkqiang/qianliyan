package utilities

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// Color policy lives in one place:
//   - captured output (tests, embeds) never gets escapes;
//   - NO_COLOR disables colour, per no-color.org;
//   - FORCE_COLOR / CLICOLOR_FORCE enables it even through a pipe;
//   - otherwise colour follows stdout being a terminal.
//
// Banner and other decorative output use InteractiveOutput instead: NO_COLOR
// asks for no colour, not for no banner.

var captured atomic.Bool

// SetOutputCaptured tells the output layer that stdout is being consumed by a
// machine channel (test harness, JSON-RPC) rather than a human.
func SetOutputCaptured(value bool) { captured.Store(value) }

// OutputCaptured reports whether machine-safe output was requested.
func OutputCaptured() bool { return captured.Load() }

func ColorEnabled() bool {
	if OutputCaptured() {
		return false
	}
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" || os.Getenv("CLICOLOR_FORCE") != "" {
		return true
	}
	return stdoutIsTerminal()
}

func InteractiveOutput() bool {
	if OutputCaptured() {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" || os.Getenv("CLICOLOR_FORCE") != "" {
		return true
	}
	return stdoutIsTerminal()
}

// Paint wraps text in an ANSI SGR sequence when colour is enabled.
func Paint(text string, color string) string {
	if !ColorEnabled() || color == "" {
		return text
	}
	return color + text + constants.ColorReset
}

func Dim(text string) string     { return Paint(text, constants.ColorDim) }
func Bold(text string) string    { return Paint(text, constants.ColorBold) }
func Gray(text string) string    { return Paint(text, constants.ColorGray) }
func Green(text string) string   { return Paint(text, constants.ColorGreen) }
func Cyan(text string) string    { return Paint(text, constants.ColorCyan) }
func Yellow(text string) string  { return Paint(text, constants.ColorYellow) }
func Red(text string) string     { return Paint(text, constants.ColorRed) }
func Magenta(text string) string { return Paint(text, constants.ColorMagenta) }
func Blue(text string) string    { return Paint(text, constants.ColorBlue) }

// Fg converts "#rrggbb" (or "rrggbb") into a 24-bit foreground sequence.
// Invalid input returns "", so callers can treat colour as best effort.
func Fg(hex string) string {
	r, g, b, ok := parseHex(hex)
	if !ok || !ColorEnabled() {
		return ""
	}
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b)
}

// Bg converts a hex colour into a 24-bit background sequence.
func Bg(hex string) string {
	r, g, b, ok := parseHex(hex)
	if !ok || !ColorEnabled() {
		return ""
	}
	return fmt.Sprintf("\033[48;2;%d;%d;%dm", r, g, b)
}

// Hex paints text with a truecolour foreground.
func Hex(text string, hex string) string {
	code := Fg(hex)
	if code == "" {
		return text
	}
	return code + text + constants.ColorReset
}

func parseHex(hex string) (int, int, int, bool) {
	value := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(value) != 6 {
		return 0, 0, 0, false
	}
	number, err := strconv.ParseUint(value, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(number>>16) & 0xFF, int(number>>8) & 0xFF, int(number) & 0xFF, true
}

// StripANSI removes SGR/CSI sequences, used when measuring already-coloured
// strings or writing plain-text snapshots.
func StripANSI(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))

	for index := 0; index < len(text); index++ {
		if text[index] != 0x1b {
			builder.WriteByte(text[index])
			continue
		}
		if index+1 < len(text) && text[index+1] == '[' {
			index += 2
			for index < len(text) {
				char := text[index]
				if char >= 0x40 && char <= 0x7e {
					break
				}
				index++
			}
			continue
		}
		index++
	}

	return builder.String()
}
