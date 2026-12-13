package functions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const layersUsage = `Usage: qianliyan layers [options]

Fetch every selected layer once and print the sensor catalogue with status,
track count, source, age and latency.

Options:
  --offline            cache only; no network
  --demo               synthetic data
  --all                enable every layer
  --layers <list>      enable only these layers
  --live-only          hide static reference layers
  --timeout <sec>      total probe timeout (default 90)
  --json               machine-readable output
  --verbose            explain source decisions

Examples:
  qianliyan layers
  qianliyan layers --offline
  qianliyan layers --demo --all
  qianliyan layers --json | jq '.[] | select(.status=="OFFLINE")'`

type probeOptions struct {
	json     bool
	offline  bool
	demo     bool
	all      bool
	liveOnly bool
	verbose  bool
	timeout  time.Duration
	layers   []model.LayerID
	min      int
	help     bool
	once     bool
	bell     bool
	interval time.Duration
}

func parseProbeOptions(args []string, defaultTimeout time.Duration) (probeOptions, error) {
	options := probeOptions{timeout: defaultTimeout, min: 3}
	for index := 0; index < len(args); index++ {
		name, inline, hasInline := splitFlag(args[index])
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			index++
			return args[index], nil
		}
		switch name {
		case "-h", "--help":
			options.help = true
		case "--json":
			options.json = true
		case "--offline":
			options.offline = true
		case "--demo":
			options.demo = true
			options.offline = true
		case "--all":
			options.all = true
		case "--live-only":
			options.liveOnly = true
		case "--verbose":
			options.verbose = true
			utilities.SetVerbose(true)
		case "--once":
			options.once = true
		case "--bell":
			options.bell = true
		case "--interval":
			raw, err := value()
			if err != nil {
				return options, err
			}
			seconds, err := time.ParseDuration(raw + "s")
			if err != nil || seconds < 30*time.Second || seconds > 86400*time.Second {
				return options, fmt.Errorf("--interval must be between 30 and 86400 seconds")
			}
			options.interval = seconds
		case "--layers":
			raw, err := value()
			if err != nil {
				return options, err
			}
			layers, err := parseLayerSpec(raw)
			if err != nil {
				return options, err
			}
			options.layers = layers
		case "--timeout":
			raw, err := value()
			if err != nil {
				return options, err
			}
			seconds, err := time.ParseDuration(raw + "s")
			if err != nil || seconds < 5*time.Second || seconds > 600*time.Second {
				return options, fmt.Errorf("--timeout must be between 5 and 600 seconds")
			}
			options.timeout = seconds
		case "--min-severity":
			raw, err := value()
			if err != nil {
				return options, err
			}
			level, err := parseSeverity(raw)
			if err != nil {
				return options, err
			}
			options.min = level
		default:
			if len(name) > 0 && name[0] == '-' {
				return options, fmt.Errorf("unknown option %s", name)
			}
			return options, fmt.Errorf("unexpected argument %q", args[index])
		}
	}
	return options, nil
}

func (o probeOptions) config() pipeline.Config {
	return pipeline.Config{
		Offline: o.offline, Demo: o.demo, Seed: 1,
		CacheTTL: 10 * time.Minute,
		Enabled:  o.layers, EnableAll: o.all,
	}
}

// layerReport is the JSON shape for `layers --json`. Field names are stable:
// automation is expected to consume them.
type layerReport struct {
	Layer      string `json:"layer"`
	Label      string `json:"label"`
	Status     string `json:"status"`
	Tracks     int    `json:"tracks"`
	Source     string `json:"source"`
	AgeSeconds int64  `json:"age_seconds"`
	LatencyMS  int64  `json:"latency_ms"`
	Live       bool   `json:"live"`
	Cache      bool   `json:"from_cache"`
	Error      string `json:"error,omitempty"`
}

// Layers implements `qianliyan layers`.
func Layers(args []string) error {
	options, err := parseProbeOptions(args, 90*time.Second)
	if err != nil {
		return err
	}
	if options.help {
		printUsage(layersUsage)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.timeout)
	defer cancel()

	var client *http.Client
	if !options.demo {
		client = feeds.NewClient()
	}
	states := pipeline.SyncAll(ctx, options.config(), client)

	rows := make([]layerReport, 0, len(states))
	for _, state := range states {
		if options.layers != nil || options.liveOnly {
			if !state.Enabled {
				continue
			}
		}
		if options.liveOnly && !state.Def.Live {
			continue
		}
		age := int64(-1)
		if !state.LastSuccess.IsZero() {
			age = int64(time.Since(state.LastSuccess).Seconds())
		}
		rows = append(rows, layerReport{
			Layer: string(state.Def.ID), Label: state.Def.Label,
			Status: string(state.Status), Tracks: state.Count(),
			Source: state.Source, AgeSeconds: age,
			LatencyMS: state.Elapsed.Milliseconds(), Live: state.Def.Live,
			Cache: state.FromCache, Error: state.LastError,
		})
	}

	if options.json {
		encoded, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return err
		}
		utilities.Println(string(encoded))
		return nil
	}

	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		age := "—"
		switch {
		case row.AgeSeconds == 0:
			age = "0s"
		case row.AgeSeconds > 0:
			age = utilities.FormatAge(time.Duration(row.AgeSeconds) * time.Second)
		}
		tableRows = append(tableRows, []string{
			row.Label, row.Status, utilities.HumanInt(row.Tracks), row.Source,
			age, fmt.Sprintf("%dms", row.LatencyMS),
		})
	}

	utilities.Heading("SENSOR CATALOGUE", fmt.Sprintf("%d layers · %s", len(rows), displayRuntimeMode(options)))
	utilities.ColoredTable("", []string{"LAYER", "STATUS", "TRACKS", "SOURCE", "AGE", "LAT"},
		[]func(string) string{
			utilities.Bold,
			func(value string) string { return utilities.Paint(value, statusCLIColor(value)) },
			nil, utilities.Dim, utilities.Dim, utilities.Dim,
		}, tableRows)

	healthy, enabled, tracks := 0, 0, 0
	for _, state := range states {
		if !state.Enabled {
			continue
		}
		enabled++
		if state.Healthy() {
			healthy++
		}
		tracks += state.Count()
	}
	utilities.Println()
	utilities.KeyValues([]utilities.KeyValue{
		{Key: "Healthy", Value: fmt.Sprintf("%d/%d enabled layers", healthy, enabled)},
		{Key: "Tracks", Value: utilities.HumanInt(tracks)},
		{Key: "Cache", Value: fmt.Sprintf("%s (%s)", storage.Runtime().Cache, humanBytes(storage.CacheBytes()))},
		{Key: "Data", Value: displayRuntimeMode(options)},
	})
	return nil
}

func statusCLIColor(status string) string {
	switch status {
	case string(model.StatusActive):
		return constants.ColorGreen
	case string(model.StatusCached):
		return constants.ColorYellow
	case string(model.StatusOffline):
		return constants.ColorRed
	case string(model.StatusAcquiring):
		return constants.ColorCyan
	default:
		return constants.ColorGray
	}
}

func displayRuntimeMode(options probeOptions) string {
	switch {
	case options.demo:
		return "DEMO (synthetic)"
	case options.offline:
		return "OFFLINE (cache)"
	default:
		return "LIVE"
	}
}

func humanBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit && exp < 3; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGT"[exp])
}

func statusRank(status string) int {
	switch status {
	case string(model.StatusOffline):
		return 3
	case string(model.StatusCached):
		return 2
	case string(model.StatusActive):
		return 1
	default:
		return 0
	}
}
