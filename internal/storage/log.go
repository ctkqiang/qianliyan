package storage

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// SessionLog is the flight recorder behind every TUI run: feed transitions,
// target locks, palette commands and errors. It is deliberately append-only
// text rather than JSONL so an operator can `tail -f` it during an incident.

type SessionLog struct {
	mu     sync.Mutex
	file   *os.File
	path   string
	closed bool
}

// OpenSessionLog creates the log file, creating runtime directories if needed.
func OpenSessionLog() (*SessionLog, error) {
	if _, err := EnsureRuntimeDirs(); err != nil {
		return nil, err
	}
	path := SessionLogPath()
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, constants.FILE_PERMISSION)
	if err != nil {
		return nil, err
	}
	log := &SessionLog{file: file, path: path}
	log.Writef("session start  version=%s  platform=%s", constants.EffectiveVersion(), runtime.GOOS)
	return log, nil
}

// Writef appends one timestamped line. Errors are swallowed on purpose: losing a
// log line must never take down the console.
func (l *SessionLog) Writef(format string, args ...any) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.file == nil {
		return
	}
	line := fmt.Sprintf("%s  %s\n", time.Now().UTC().Format(time.RFC3339), fmt.Sprintf(format, args...))
	_, _ = l.file.WriteString(line)
}

func (l *SessionLog) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

func (l *SessionLog) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	l.closed = true
	if l.file != nil {
		l.WritefLocked("session end")
		_ = l.file.Sync()
		_ = l.file.Close()
	}
}

// WritefLocked exists only so Close can log after taking the mutex without
// deadlocking on itself.
func (l *SessionLog) WritefLocked(format string, args ...any) {
	line := fmt.Sprintf("%s  %s\n", time.Now().UTC().Format(time.RFC3339), fmt.Sprintf(format, args...))
	_, _ = l.file.WriteString(line)
}
