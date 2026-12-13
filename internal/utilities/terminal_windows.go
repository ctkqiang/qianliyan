//go:build windows

// terminal_windows.go fills the same capability hooks for Windows consoles.
// Width/height come from GetConsoleScreenBufferInfo; TTY detection uses
// GetConsoleMode, which fails for pipes and files.

package utilities

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

func querySize(handle syscall.Handle) (int, int, bool) {
	var info consoleScreenBufferInfo
	result, _, _ := procGetConsoleScreenBufferInfo.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&info)),
	)
	if result == 0 {
		return 0, 0, false
	}
	width := int(info.Window.Right-info.Window.Left) + 1
	height := int(info.Window.Bottom-info.Window.Top) + 1
	return width, height, width > 0 && height > 0
}

func terminalWidth() int {
	if width, _, ok := querySize(syscall.Stdout); ok {
		return width
	}
	return 0
}

func stdoutIsTTY() bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Stdout, &mode) == nil
}

func StdinIsTerminal() bool {
	var mode uint32
	return syscall.GetConsoleMode(syscall.Stdin, &mode) == nil
}

func TerminalSize() (int, int) {
	if width, height, ok := querySize(syscall.Stdout); ok {
		return width, height
	}
	return 0, 0
}

// Silence "imported and not used" on toolchains where os is only used by
// build-tagged siblings.
var _ = os.Stdout
