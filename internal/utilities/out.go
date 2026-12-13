package utilities

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// Single output gateway. Panels, tables and log lines all pass through here so
// a future dynamic spinner can pause itself without racing normal writes.
//
// The TUI deliberately does not use these helpers: it writes complete frames to
// the alternate screen through its own canvas. CLI output stays line-oriented.

var (
	outputMu       sync.Mutex
	lastWriteBlank = true
)

func Printf(format string, args ...any) {
	outputMu.Lock()
	defer outputMu.Unlock()
	writeLocked(fmt.Sprintf(format, args...))
}

func Println(args ...any) {
	outputMu.Lock()
	defer outputMu.Unlock()
	writeLocked(fmt.Sprintln(args...))
}

func Print(args ...any) {
	outputMu.Lock()
	defer outputMu.Unlock()
	writeLocked(fmt.Sprint(args...))
}

// Blank emits one empty line at most, so banner + heading cannot create a
// double gap.
func Blank() {
	outputMu.Lock()
	defer outputMu.Unlock()
	if lastWriteBlank {
		return
	}
	writeLocked("\n")
}

func writeLocked(text string) {
	fmt.Fprint(os.Stdout, text)
	if strings.HasSuffix(text, "\n") {
		lastWriteBlank = strings.HasSuffix(text, "\n\n") || text == "\n"
		return
	}
	lastWriteBlank = false
}
