// Package storage owns runtime paths, cache files, session logs and the
// embedded reference catalogs. Commands never build paths by hand: the same
// helpers feed the CLI, the TUI and tests, so QIANLIYAN_HOME reliably redirects
// everything.
package storage

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
)

// RuntimePaths is the set of absolute directories touched by one run.
type RuntimePaths struct {
	Root      string
	Cache     string
	Snapshots string
	Reports   string
	Logs      string
}

// HomeDir resolves the runtime root override. QIANLIYAN_HOME exists for tests,
// for Termux external storage, and for read-only installs that cannot write to
// the user's home.
func HomeDir() string {
	if override := os.Getenv("QIANLIYAN_HOME"); override != "" {
		return override
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return home
}

// Runtime computes the directory layout without creating it.
func Runtime() RuntimePaths {
	root := filepath.Join(HomeDir(), constants.CONFIG_DIR_NAME)
	return RuntimePaths{
		Root:      root,
		Cache:     filepath.Join(root, constants.CACHE_DIR_NAME),
		Snapshots: filepath.Join(root, constants.SNAP_DIR_NAME),
		Reports:   filepath.Join(root, constants.REPORT_DIR_NAME),
		Logs:      filepath.Join(root, constants.LOG_DIR_NAME),
	}
}

// EnsureRuntimeDirs creates missing directories and returns the ones created.
// Returning the list lets first-run output say exactly what was initialised.
func EnsureRuntimeDirs() ([]string, error) {
	runtime := Runtime()
	candidates := []string{runtime.Root, runtime.Cache, runtime.Snapshots, runtime.Reports, runtime.Logs}

	created := make([]string, 0, len(candidates))
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return created, err
		}
		if err := os.MkdirAll(path, constants.DIR_PERMISSION); err != nil {
			return created, err
		}
		created = append(created, path)
	}
	return created, nil
}

// IsFirstRun reports whether the root directory exists yet.
func IsFirstRun() bool {
	_, err := os.Stat(Runtime().Root)
	return errors.Is(err, os.ErrNotExist)
}

// sanitizeName makes a layer or report name safe as a file name.
func sanitizeName(name string) string {
	runes := []rune(name)
	for index, char := range runes {
		switch {
		case char >= 'a' && char <= 'z',
			char >= 'A' && char <= 'Z',
			char >= '0' && char <= '9',
			char == '.', char == '_', char == '-':
			continue
		default:
			runes[index] = '_'
		}
	}
	sanitized := string(runes)
	switch sanitized {
	case "", ".", "..":
		return "layer"
	}
	return sanitized
}

// CachePath returns the cache file for a layer.
func CachePath(layer string) string {
	return filepath.Join(Runtime().Cache, sanitizeName(layer)+".json")
}

// SessionLogPath returns a timestamped TUI session log path.
func SessionLogPath() string {
	return filepath.Join(Runtime().Logs, "session-"+time.Now().Format("20060102-150405")+".log")
}

// ReportPath resolves an export path. Empty or "auto" gets a timestamped name;
// relative names land in reports/; absolute paths are respected.
func ReportPath(name string) (string, bool) {
	runtime := Runtime()
	automatic := false
	if name == "" || name == "auto" {
		automatic = true
		name = "brief-" + time.Now().Format("20060102-150405") + ".md"
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(runtime.Reports, name)
	}
	return name, automatic
}

// SnapshotPath resolves a frame dump path, mirroring ReportPath.
func SnapshotPath(name string) (string, bool) {
	runtime := Runtime()
	automatic := false
	if name == "" || name == "auto" {
		automatic = true
		name = "frame-" + time.Now().Format("20060102-150405") + ".svg"
	}
	if !filepath.IsAbs(name) {
		name = filepath.Join(runtime.Snapshots, name)
	}
	return name, automatic
}
