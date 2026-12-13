package utilities

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// Line-oriented logging, tuned for an operator terminal:
//
//	[*] 3/7   SATELLITES        celesTrak · 148 tracks
//	[+] 3/7   SATELLITES        148 tracks  (412ms)
//	[!]       FEED DEGRADED     NWS geometry missing on 61% of alerts
//	[-] 5/7   CONFLICT          offline
//
// No timestamps: the session clock and per-step elapsed time carry far more
// signal than a wall clock prefix on every line.

const (
	prefixInfo    = "[*]"
	prefixSuccess = "[+]"
	prefixWarn    = "[!]"
	prefixError   = "[-]"
	prefixDebug   = "[>]"
	prefixNote    = "[.]"
	prefixSkip    = "[~]"
)

var (
	logOnce    sync.Once
	logLevel   = slog.LevelInfo
	verboseMu  sync.RWMutex
	verboseSet bool
)

func Init(minLevel slog.Level) {
	logOnce.Do(func() { logLevel = minLevel })
	if logLevel <= slog.LevelDebug-4 {
		SetVerbose(true)
	}
}

func SetVerbose(enabled bool) {
	verboseMu.Lock()
	defer verboseMu.Unlock()
	verboseSet = enabled
}

func VerboseEnabled() bool {
	verboseMu.RLock()
	defer verboseMu.RUnlock()
	if verboseSet {
		return true
	}
	value := strings.ToLower(strings.TrimSpace(os.Getenv("QIANLIYAN_VERBOSE")))
	return value == "1" || value == "true" || value == "yes" || value == "on"
}

func Info(format string, args ...any)    { emit(prefixInfo, constants.ColorBlue, format, args...) }
func Success(format string, args ...any) { emit(prefixSuccess, constants.ColorGreen, format, args...) }
func Warn(format string, args ...any)    { emit(prefixWarn, constants.ColorYellow, format, args...) }
func Error(format string, args ...any)   { emit(prefixError, constants.ColorRed, format, args...) }

func Debug(format string, args ...any) {
	if !VerboseEnabled() {
		return
	}
	emit(prefixDebug, constants.ColorMagenta, format, args...)
}

// Note explains a decision ("why this source", "why this cutoff"). Only visible
// with --verbose, so normal runs stay terse.
func Note(format string, args ...any) {
	if !VerboseEnabled() {
		return
	}
	emit(prefixNote, constants.ColorDim, format, args...)
}

func Fatal(format string, args ...any) {
	Error(format, args...)
	os.Exit(constants.ExitError)
}

func emit(prefix string, color string, format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	message = strings.ReplaceAll(message, "\n", "\n    ")

	if !ColorEnabled() {
		Printf("%s %s\n", prefix, message)
		return
	}
	Printf("%s%s%s %s\n", color, prefix, constants.ColorReset, message)
}
