// Package version extracts build provenance from Go's embedded build info.
// release binaries can be identified without trusting a hand-maintained string.
package version

import (
	"runtime/debug"
	"strings"
)

// Source classifies how this binary was produced: a tagged release build, a
// `go install module@version` build, or a local development build.
func Source(buildVersion string) string {
	if buildVersion != "" {
		return "release (ldflags)"
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return "go install (" + info.Main.Version + ")"
	}
	return "local build"
}

// setting returns a vcs.* build setting.
func setting(key string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, entry := range info.Settings {
		if entry.Key == key {
			return entry.Value
		}
	}
	return ""
}

// Commit returns the VCS revision (with a -dirty suffix when applicable).
func Commit() string {
	revision := setting("vcs.revision")
	if revision == "" {
		return ""
	}
	if len(revision) > 12 {
		revision = revision[:12]
	}
	if IsDirty("") {
		revision += "-dirty"
	}
	return revision
}

// IsDirty reports whether the working tree had uncommitted changes at build.
func IsDirty(version string) bool {
	if strings.Contains(version, "dirty") {
		return true
	}
	return setting("vcs.modified") == "true"
}

// BuildTime returns the VCS commit timestamp, if the toolchain recorded one.
func BuildTime() string {
	return setting("vcs.time")
}
