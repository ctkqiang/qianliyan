package utilities

import (
	"fmt"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// Step traces one numbered phase of a command:
//
//	[*] 3/7  SATELLITES       celestrak.com · stations+visual
//	[+] 3/7  SATELLITES       148 tracks  (412ms)
//
// The counter answers "how much is left", the title column keeps a vertical
// scan possible, and the elapsed suffix distinguishes a slow network from a
// slow parser. All methods tolerate a nil receiver so callers can drop tracing
// without branching everywhere.

type Step struct {
	Index int
	Total int
	Title string

	started  time.Time
	finished bool
	width    int
}

func StepStart(index int, total int, title string, detail string) *Step {
	step := &Step{Index: index, Total: total, Title: title, started: time.Now()}
	step.width = 24
	if budget := ContentWidth(); budget > 0 {
		available := budget - Width(step.counter()) - 2
		if available < step.width {
			step.width = available
		}
	}
	if step.width < 10 {
		step.width = 10
	}
	step.print(prefixInfo, constants.ColorBlue, detail)
	return step
}

func (s *Step) Done(detail string) {
	if s == nil || s.finished {
		return
	}
	s.finished = true
	s.print(prefixSuccess, constants.ColorGreen, withElapsed(detail, time.Since(s.started)))
}

func (s *Step) Fail(detail string) {
	if s == nil || s.finished {
		return
	}
	s.finished = true
	s.print(prefixError, constants.ColorRed, withElapsed(detail, time.Since(s.started)))
}

func (s *Step) Skip(detail string) {
	if s == nil || s.finished {
		return
	}
	s.finished = true
	s.print(prefixSkip, constants.ColorDim, detail)
}

func (s *Step) Warn(detail string) {
	if s == nil {
		return
	}
	s.print(prefixWarn, constants.ColorYellow, detail)
}

func (s *Step) Note(format string, args ...any) {
	if s == nil {
		return
	}
	Note(format, args...)
}

func (s *Step) Elapsed() time.Duration {
	if s == nil {
		return 0
	}
	return time.Since(s.started)
}

func (s *Step) counter() string {
	if s.Total <= 0 {
		return "·"
	}
	width := len(fmt.Sprintf("%d", s.Total))
	return fmt.Sprintf("%*d/%d", width, s.Index, s.Total)
}

func (s *Step) print(prefix string, color string, detail string) {
	counter := s.counter()
	label := PadRight(s.Title, s.width)
	if budget := ContentWidth(); budget > 0 {
		label = PadRight(Ellipsis(strings.TrimRight(label, " "), s.width), s.width)
	}
	if detail == "" {
		emitPrefixed(prefix, color, strings.TrimRight(counter+" "+label, " "))
		return
	}

	if budget := ContentWidth(); budget > 0 && Width(counter+" "+label+" "+detail) > budget {
		emitPrefixed(prefix, color, strings.TrimRight(counter+" "+label, " "))
		for _, line := range Wrap(detail, budget-4) {
			emitPrefixed("   ", constants.ColorDim, "    "+line)
		}
		return
	}
	emitPrefixed(prefix, color, counter+" "+label+" "+detail)
}

func emitPrefixed(prefix string, color string, message string) {
	if !ColorEnabled() {
		Printf("%s %s\n", prefix, message)
		return
	}
	Printf("%s%s%s %s\n", color, prefix, constants.ColorReset, message)
}

func withElapsed(detail string, elapsed time.Duration) string {
	stamp := "(" + FormatDuration(elapsed) + ")"
	if strings.TrimSpace(detail) == "" {
		return stamp
	}
	return detail + "  " + stamp
}

// FormatDuration prints ms under a second, one decimal for seconds, and mSSs
// beyond a minute.
func FormatDuration(elapsed time.Duration) string {
	switch {
	case elapsed < time.Millisecond:
		return fmt.Sprintf("%dµs", elapsed.Microseconds())
	case elapsed < time.Second:
		return fmt.Sprintf("%dms", elapsed.Milliseconds())
	case elapsed < time.Minute:
		return fmt.Sprintf("%.1fs", elapsed.Seconds())
	default:
		return fmt.Sprintf("%dm%02ds", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	}
}
