package constants

import (
	"runtime/debug"
	"strings"
)

// BuildVersion is injected at build time:
//
//	go build -ldflags "-X github.com/ctkqiang/qianliyan/internal/constants.BuildVersion=v0.1.0"
//
// When empty we fall back to the module version recorded by `go install`,
// which is the only reliable source for binaries built from a version tag
// without custom ldflags.
var BuildVersion = ""

// EffectiveVersion resolves the version shown in the banner, `version` and the
// TUI footer. "(devel)" is a local `go build` placeholder, not a release.
func EffectiveVersion() string {
	if BuildVersion != "" {
		return BuildVersion
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

// VersionLabel always exposes exactly one leading "v". BuildVersion may already
// carry the tag's v (v0.1.0), while a go install module version or a dev build
// may not; display code should never have to guess.
func VersionLabel() string {
	value := EffectiveVersion()
	if strings.HasPrefix(value, "v") {
		return value
	}
	return "v" + value
}
