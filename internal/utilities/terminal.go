package utilities

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// ClearScreen wipes the visible page before the banner. It is skipped for
// pipes, files and captured output so logs never start with an escape code.
func ClearScreen() {
	if OutputCaptured() || !stdoutIsTTY() {
		return
	}
	fmt.Fprint(os.Stdout, "\033[H\033[2J\033[3J")
}

// HumanInt groups thousands (12,480) without locale data.
func HumanInt(value int) string {
	negative := value < 0
	if negative {
		value = -value
	}
	raw := fmt.Sprintf("%d", value)
	var builder strings.Builder
	for index, char := range raw {
		if index > 0 && (len(raw)-index)%3 == 0 {
			builder.WriteByte(',')
		}
		builder.WriteRune(char)
	}
	if negative {
		return "-" + builder.String()
	}
	return builder.String()
}

// FormatAge renders a duration as a compact feed-age stamp.
func FormatAge(age time.Duration) string {
	switch {
	case age <= 0:
		return "never"
	case age < time.Minute:
		return fmt.Sprintf("%ds", int(age.Seconds()))
	case age < time.Hour:
		return fmt.Sprintf("%dm", int(age.Minutes()))
	case age < 24*time.Hour:
		return fmt.Sprintf("%dh%02dm", int(age.Hours()), int(age.Minutes())%60)
	default:
		return fmt.Sprintf("%dd", int(age.Hours()/24))
	}
}

// FormatClock renders UTC as HH:MM:SSZ, the HUD's only time format.
func FormatClock(at time.Time) string {
	return at.UTC().Format("15:04:05Z")
}

// FormatDate renders UTC as YYYY-MM-DD.
func FormatDate(at time.Time) string {
	return at.UTC().Format("2006-01-02")
}

// ShortID clips long identifiers for dense table cells while keeping the tail
// readable.
func ShortID(id string, limit int) string {
	if limit <= 0 || len(id) <= limit {
		return id
	}
	return Ellipsis(id, limit)
}

// OpenURL launches the platform's default browser. Only http(s) URLs are
// accepted: a feed URL should never be able to trigger a local file handler.
func OpenURL(raw string) error {
	if !strings.HasPrefix(raw, "http://") && !strings.HasPrefix(raw, "https://") {
		return errors.New("only http(s) URLs can be opened")
	}
	var command *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		command = exec.Command("open", raw)
	case "windows":
		command = exec.Command("rundll32", "url.dll,FileProtocolHandler", raw)
	default:
		command = exec.Command("xdg-open", raw)
	}
	return command.Start()
}
