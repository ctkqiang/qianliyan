package functions

import (
	"encoding/json"
	"fmt"
	"runtime"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
	"github.com/ctkqiang/qianliyan/internal/version"
)

const versionUsage = `Usage: qianliyan version [--json]

Print the build version, source, commit, platform and runtime directories.

Options:
  --json     machine-readable output with stable field names

Examples:
  qianliyan version
  qianliyan version --json
  qianliyan --version`

type versionReport struct {
	Version      string `json:"version"`
	Organization string `json:"organization"`
	Source       string `json:"source"`
	Commit       string `json:"commit,omitempty"`
	BuildTime    string `json:"build_time,omitempty"`
	Platform     string `json:"platform"`
	Go           string `json:"go"`
	Repo         string `json:"repo"`
	DataDir      string `json:"data_dir"`
	CacheDir     string `json:"cache_dir"`
}

// Version implements `qianliyan version`.
func Version(args []string) error {
	jsonOutput := false
	for _, argument := range args {
		switch argument {
		case "-h", "--help":
			printUsage(versionUsage)
			return nil
		case "--json":
			jsonOutput = true
		default:
			return fmt.Errorf("unknown option %s (use --json)", argument)
		}
	}

	report := versionReport{
		Version:      constants.EffectiveVersion(),
		Organization: organizationName(),
		Source:       version.Source(constants.BuildVersion),
		Commit:       version.Commit(),
		BuildTime:    version.BuildTime(),
		Platform:     runtime.GOOS + "/" + runtime.GOARCH,
		Go:           runtime.Version(),
		Repo:         constants.REPO,
		DataDir:      storage.Runtime().Root,
		CacheDir:     storage.Runtime().Cache,
	}

	if jsonOutput {
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		utilities.Println(string(encoded))
		return nil
	}

	pairs := []utilities.KeyValue{
		{Key: "Version", Value: report.Version},
		{Key: "Codename", Value: constants.CODENAME + " // " + constants.DISPLAY},
		{Key: "Organization", Value: report.Organization},
		{Key: "Source", Value: report.Source},
	}
	if report.Commit != "" {
		pairs = append(pairs, utilities.KeyValue{Key: "Commit", Value: report.Commit})
	}
	if report.BuildTime != "" {
		pairs = append(pairs, utilities.KeyValue{Key: "Commit time", Value: report.BuildTime})
	}
	pairs = append(pairs,
		utilities.KeyValue{Key: "Platform", Value: report.Platform},
		utilities.KeyValue{Key: "Go", Value: report.Go},
		utilities.KeyValue{Key: "Repository", Value: report.Repo},
		utilities.KeyValue{Key: "Data dir", Value: report.DataDir},
		utilities.KeyValue{Key: "Cache dir", Value: report.CacheDir},
	)
	utilities.KeyValues(pairs)
	return nil
}

// DisplayVersion is the version string used by the TUI and briefs.
func DisplayVersion() string { return constants.EffectiveVersion() }
