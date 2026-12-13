//go:build !windows

package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Raw mode is delegated to POSIX stty. It is present on macOS, every Linux
// distribution we target and Termux, and it avoids a syscall/termios struct per
// platform. The previous state is captured verbatim and restored on exit.

type termState struct {
	saved string
}

func makeRaw() (*termState, error) {
	capture := exec.Command("stty", "-g")
	capture.Stdin = os.Stdin
	saved, err := capture.Output()
	if err != nil {
		return nil, fmt.Errorf("stty -g: %w (is stdin a terminal?)", err)
	}

	apply := exec.Command("stty", "-echo", "-icanon", "-isig", "min", "1", "time", "0")
	apply.Stdin = os.Stdin
	if output, err := apply.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("stty raw: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return &termState{saved: strings.TrimSpace(string(saved))}, nil
}

func (s *termState) restore() {
	if s == nil || s.saved == "" {
		return
	}
	restore := exec.Command("stty", s.saved)
	restore.Stdin = os.Stdin
	_ = restore.Run()
}
