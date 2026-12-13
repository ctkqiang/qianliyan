package functions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const feedsUsage = `Usage: qianliyan feeds [options]

Probe every enabled source with a full request and report health, latency,
track count and cache state. Failures are listed first.

Options:
  --offline            cache only; no network
  --demo               synthetic data
  --all                probe every layer
  --layers <list>      probe only these layers
  --timeout <sec>      total probe timeout (default 60)
  --json               machine-readable output
  --verbose            print source URLs and failure context

Examples:
  qianliyan feeds
  qianliyan feeds --json | jq '.[] | select(.status != "ACTIVE")'
  qianliyan feeds --offline`

type feedHealth struct {
	Layer     string `json:"layer"`
	Status    string `json:"status"`
	Tracks    int    `json:"tracks"`
	LatencyMS int64  `json:"latency_ms"`
	Cache     bool   `json:"from_cache"`
	Source    string `json:"source"`
	Error     string `json:"error,omitempty"`
}

// Feeds implements `qianliyan feeds`.
func Feeds(args []string) error {
	options, err := parseProbeOptions(args, 60*time.Second)
	if err != nil {
		return err
	}
	if options.help {
		printUsage(feedsUsage)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.timeout)
	defer cancel()

	var client *http.Client
	if !options.demo {
		client = feeds.NewClient()
	}
	states := pipeline.SyncAll(ctx, options.config(), client)

	rows := make([]feedHealth, 0, len(states))
	for _, state := range states {
		if !state.Enabled {
			continue
		}
		rows = append(rows, feedHealth{
			Layer: string(state.Def.ID), Status: string(state.Status),
			Tracks: state.Count(), LatencyMS: state.Elapsed.Milliseconds(),
			Cache: state.FromCache, Source: state.Source, Error: state.LastError,
		})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		ri, rj := statusRank(rows[i].Status), statusRank(rows[j].Status)
		if ri != rj {
			return ri > rj
		}
		return rows[i].LatencyMS > rows[j].LatencyMS
	})

	if options.json {
		encoded, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return err
		}
		utilities.Println(string(encoded))
		return nil
	}

	utilities.Heading("FEED HEALTH", displayRuntimeMode(options))
	tableRows := make([][]string, 0, len(rows))
	for _, row := range rows {
		detail := row.Source
		if row.Error != "" {
			detail = row.Error
		}
		tableRows = append(tableRows, []string{
			row.Layer, row.Status, fmt.Sprintf("%dms", row.LatencyMS),
			utilities.HumanInt(row.Tracks), boolLabel(row.Cache), detail,
		})
	}
	utilities.ColoredTable("", []string{"LAYER", "STATUS", "LAT", "TRACKS", "CACHE", "SOURCE / ERROR"},
		[]func(string) string{
			utilities.Bold,
			func(value string) string { return utilities.Paint(value, statusCLIColor(value)) },
			utilities.Dim, nil, utilities.Dim, utilities.Dim,
		}, tableRows)

	failed, cached, active := 0, 0, 0
	for _, row := range rows {
		switch row.Status {
		case "OFFLINE":
			failed++
		case "CACHED":
			cached++
		case "ACTIVE":
			active++
		}
	}
	utilities.Println()
	utilities.KeyValues([]utilities.KeyValue{
		{Key: "Active", Value: fmt.Sprintf("%d", active)},
		{Key: "Cached", Value: fmt.Sprintf("%d", cached)},
		{Key: "Offline", Value: fmt.Sprintf("%d", failed)},
		{Key: "Mode", Value: displayRuntimeMode(options)},
	})

	if options.verbose {
		utilities.Heading("SOURCES", "")
		for _, state := range states {
			if !state.Enabled {
				continue
			}
			url := state.Def.SourceURL
			if url == "" {
				url = "embedded catalog"
			}
			utilities.Printf("    %-12s %s\n", state.Def.ID, utilities.Cyan(url))
		}
	}
	return nil
}

func boolLabel(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}
