package tui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Screen owns the alternate screen and the frame diff. It writes only rows that
// changed since the previous frame; at 10 FPS a mostly-static HUD costs a few
// hundred bytes per tick instead of a full repaint.
type Screen struct {
	writer   *bufio.Writer
	state    *termState
	width    int
	height   int
	previous []string
	active   bool
}

// OpenScreen switches to the alternate screen. It refuses non-TTY stdin so
// `qianliyan globe | cat` cannot leave a shell in raw mode.
func OpenScreen() (*Screen, error) {
	if !utilities.StdinIsTerminal() {
		return nil, fmt.Errorf("stdin is not a terminal")
	}
	state, err := makeRaw()
	if err != nil {
		return nil, err
	}

	screen := &Screen{
		writer: bufio.NewWriterSize(os.Stdout, 1<<16),
		state:  state,
		active: true,
	}
	// Alternate screen, hide cursor, disable line wrap, clear.
	fmt.Fprint(screen.writer, "\033[?1049h\033[?25l\033[?7l\033[2J\033[H")
	if err := screen.writer.Flush(); err != nil {
		screen.Close()
		return nil, err
	}
	screen.Resize()
	return screen, nil
}

// Resize refreshes the cached dimensions and returns true when they changed.
func (s *Screen) Resize() bool {
	width, height := utilities.TerminalSize()
	if width <= 0 || height <= 0 {
		if s.width == 0 {
			s.width, s.height = 120, 40
		}
		return false
	}
	if width == s.width && height == s.height {
		return false
	}
	s.width, s.height = width, height
	s.previous = nil
	fmt.Fprint(s.writer, "\033[0m\033[2J")
	return true
}

func (s *Screen) Size() (int, int) {
	if s.width == 0 {
		s.Resize()
	}
	return s.width, s.height
}

// Draw diffs the canvas against the previous frame and writes changed rows.
func (s *Screen) Draw(canvas *Canvas) error {
	if canvas.Width() != s.width || canvas.Height() != s.height {
		return fmt.Errorf("canvas %dx%d does not match screen %dx%d",
			canvas.Width(), canvas.Height(), s.width, s.height)
	}

	lines := canvas.ANSI(true)
	var builder strings.Builder
	// DEC 2026 synchronized update: terminals that implement it present the
	// frame atomically; terminals that do not ignore the sequence. This removes
	// the mid-redraw tearing that makes a diffed TUI look corrupted.
	builder.WriteString("\033[?2026h")
	for y, line := range lines {
		if y < len(s.previous) && s.previous[y] == line {
			continue
		}
		// Move to the row, write, clear leftovers. \033[K is cheap and keeps
		// shortened rows from leaving artefacts.
		fmt.Fprintf(&builder, "\033[%d;1H%s\033[K", y+1, line)
	}
	s.previous = lines
	builder.WriteString("\033[?2026l")

	if builder.Len() <= len("\033[?2026h\033[?2026l") {
		return nil
	}
	if _, err := s.writer.WriteString(builder.String()); err != nil {
		return err
	}
	return s.writer.Flush()
}

// Clear forces a full repaint on the next frame.
func (s *Screen) Clear() {
	s.previous = nil
	fmt.Fprint(s.writer, "\033[0m\033[2J\033[H")
	_ = s.writer.Flush()
}

func (s *Screen) Bell() {
	fmt.Fprint(s.writer, "\a")
	_ = s.writer.Flush()
}

// Close restores the terminal. It is idempotent so both the normal exit path
// and a deferred panic cleanup can call it.
func (s *Screen) Close() {
	if s == nil || !s.active {
		return
	}
	s.active = false
	fmt.Fprint(s.writer, "\033[0m\033[?7h\033[?25h\033[?1049l")
	_ = s.writer.Flush()
	if s.state != nil {
		s.state.restore()
	}
}
