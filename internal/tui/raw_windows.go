//go:build windows

package tui

import (
	"fmt"
	"syscall"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

// Windows console raw mode. ENABLE_VIRTUAL_TERMINAL_INPUT lets the console
// deliver arrow-key sequences instead of translating them, and the matching
// output flag makes our ANSI frames render correctly.

const (
	enableProcessedInput    = 0x0001
	enableLineInput         = 0x0002
	enableEchoInput         = 0x0004
	enableVirtualTerminal   = 0x0004
	enableVirtualTerminalIn = 0x0200
)

type termState struct {
	inputMode  uint32
	outputMode uint32
}

func makeRaw() (*termState, error) {
	inputMode, err := consoleMode(syscall.Stdin)
	if err != nil {
		return nil, fmt.Errorf("GetConsoleMode(stdin): %w", err)
	}
	outputMode, err := consoleMode(syscall.Stdout)
	if err != nil {
		return nil, fmt.Errorf("GetConsoleMode(stdout): %w", err)
	}

	newInput := inputMode &^ (enableProcessedInput | enableLineInput | enableEchoInput)
	newInput |= enableVirtualTerminalIn
	if err := setConsoleMode(syscall.Stdin, newInput); err != nil {
		return nil, fmt.Errorf("SetConsoleMode(stdin): %w", err)
	}
	newOutput := outputMode | enableVirtualTerminal
	if err := setConsoleMode(syscall.Stdout, newOutput); err != nil {
		_ = setConsoleMode(syscall.Stdin, inputMode)
		return nil, fmt.Errorf("SetConsoleMode(stdout): %w", err)
	}

	return &termState{inputMode: inputMode, outputMode: outputMode}, nil
}

func consoleMode(handle syscall.Handle) (uint32, error) {
	var mode uint32
	err := syscall.GetConsoleMode(handle, &mode)
	return mode, err
}

func (s *termState) restore() {
	if s == nil {
		return
	}
	_ = setConsoleMode(syscall.Stdin, s.inputMode)
	_ = setConsoleMode(syscall.Stdout, s.outputMode)
}

func setConsoleMode(handle syscall.Handle, mode uint32) error {
	result, _, lastErr := procSetConsoleMode.Call(uintptr(handle), uintptr(mode))
	if result == 0 {
		return lastErr
	}
	return nil
}
