// Package constants is the single place where the tool's identity, palette,
// runtime directory names and defaults live. Commands read from here instead
// of hard-coding strings, so a rename never leaves stale text behind.
package constants

import (
	"log/slog"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// Identity. REPO is part of the release story: `version` and the banner link
// back to the canonical repository.
const (
	TOOL_NAME   = "qianliyan"
	CODENAME    = "千里眼"
	DISPLAY     = "QIANLIYAN"
	REPO        = "https://github.com/ctkqiang/qianliyan"
	MODULE_PATH = "github.com/ctkqiang/qianliyan"
	TAGLINE     = "GLOBAL ISR CONSOLE · TERMINAL EDITION"
)

// Runtime layout. A single hidden directory keeps caches, session logs and
// exported briefs together; QIANLIYAN_HOME relocates everything for tests,
// Termux (external storage) and air-gapped deployments.
const (
	CONFIG_DIR_NAME = ".qianliyan"
	CACHE_DIR_NAME  = "cache"
	SNAP_DIR_NAME   = "snapshots"
	REPORT_DIR_NAME = "reports"
	LOG_DIR_NAME    = "logs"

	DIR_PERMISSION  = 0o750
	FILE_PERMISSION = 0o600
)

// ANSI building blocks. Kept compatible with the colors PwnCamera uses so the
// two tools feel like siblings on the same operator's terminal.
const (
	ColorReset   = "\033[0m"
	ColorBold    = "\033[1m"
	ColorDim     = "\033[2m"
	ColorItalic  = "\033[3m"
	ColorBlink   = "\033[5m"
	ColorReverse = "\033[7m"
	ColorGray    = "\033[90m"
	ColorBlue    = "\033[34m"
	ColorCyan    = "\033[36m"
	ColorGreen   = "\033[32m"
	ColorYellow  = "\033[33m"
	ColorRed     = "\033[31m"
	ColorMagenta = "\033[35m"
	ColorWhite   = "\033[37m"
)

// Network defaults. Feeds are public and rate-limited; one global timeout and
// one retry budget keep a dead source from stalling the whole console.
const (
	DEFAULT_TIMEOUT    = 12 // seconds
	SLOW_TIMEOUT       = 25 // seconds, emergency feeds and big payloads
	DEFAULT_CACHE_TTL  = 10 * 60
	MAX_ENTITIES_LAYER = 4000
	USER_AGENT         = "qianliyan/0.1 (+https://github.com/ctkqiang/qianliyan)"

	MIN_TERM_WIDTH  = 68
	MIN_TERM_HEIGHT = 24
	FRAME_RATE      = 10 // frames per second
	ROTATE_DEGREES  = 0.6
)

// Developer metadata mirrors PwnCamera's author card so both tools answer
// `version` and `man` with the same provenance block.
var DeveloperMetadata = model.Developer{
	Name:         "钟智强",
	Organisation: "哪吒网络安全",
	Email:        "johnmelodymel@qq.com",
	Weixin:       "ctkqiang",
	Version:      EffectiveVersion(),
	ProjectUrl:   REPO,
}

// Exit codes are part of the public contract: scripts branch on them.
const (
	ExitOK        = 0
	ExitError     = 1
	ExitUsage     = 2
	ExitInterrupt = 130
)

// Log levels mirror PwnCamera's constants so the logging helper can be shared
// conceptually across the two tools.
const (
	LevelVerbose = slog.LevelDebug - 4
	LevelDebug   = slog.LevelDebug
	LevelInfo    = slog.LevelInfo
	LevelWarn    = slog.LevelWarn
	LevelError   = slog.LevelError
)
