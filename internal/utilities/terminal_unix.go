//go:build !windows

// terminal_unix.go probes terminal capabilities with ioctl. Only two syscalls
// differ across platforms, so build tags are cheaper than a platform package.

package utilities

import (
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

func querySize(fd uintptr) (int, int, bool) {
	var size winsize
	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
	)
	if errno != 0 || size.Col == 0 || size.Row == 0 {
		return 0, 0, false
	}
	return int(size.Col), int(size.Row), true
}

func terminalWidth() int {
	if width, _, ok := querySize(os.Stdout.Fd()); ok {
		return width
	}
	return 0
}

func stdoutIsTTY() bool {
	_, _, ok := querySize(os.Stdout.Fd())
	return ok
}

// StdinIsTerminal is what the TUI checks before switching to raw mode.
func StdinIsTerminal() bool {
	_, _, ok := querySize(os.Stdin.Fd())
	return ok
}

// TerminalSize returns (columns, rows); zeros mean "unknown".
func TerminalSize() (int, int) {
	if width, height, ok := querySize(os.Stdout.Fd()); ok {
		return width, height
	}
	return 0, 0
}
