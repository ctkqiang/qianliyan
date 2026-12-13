package functions

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/report"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const briefUsage = `Usage: qianliyan brief [options]

Render the current picture as a Markdown ISR brief (or JSON). Defaults to
stdout; use --out auto to write into ~/.qianliyan/reports.

Options:
  --offline            cached data only
  --demo               synthetic data, clearly labelled
  --all                enable every layer
  --layers <list>      enable only these layers
  --min-severity <1-5> wire cutoff (default 3)
  --out <path|auto>    write to a file instead of stdout
  --json               emit the machine-readable payload
  --timeout <sec>      total fetch timeout (default 90)

Examples:
  qianliyan brief
  qianliyan brief --out auto
  qianliyan brief --offline --out /tmp/sitrep.md
  qianliyan brief --json | jq '.layers[] | {layer: .Def.ID, tracks: (.Entities|length)}'`

// Brief implements `qianliyan brief`.
func Brief(args []string) error {
	outPath := ""
	cleaned := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		name, inline, hasInline := splitFlag(args[index])
		if name != "--out" {
			cleaned = append(cleaned, args[index])
			continue
		}
		if hasInline {
			outPath = inline
			continue
		}
		if index+1 >= len(args) {
			return fmt.Errorf("--out needs a path (or auto)")
		}
		index++
		outPath = args[index]
	}

	options, err := parseProbeOptions(cleaned, 90*time.Second)
	if err != nil {
		return err
	}
	if options.help {
		printUsage(briefUsage)
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), options.timeout)
	defer cancel()

	var client *http.Client
	if !options.demo {
		client = feeds.NewClient()
	}
	states := pipeline.SyncAll(ctx, options.config(), client)

	headlines := feeds.DemoHeadlines()
	if !options.demo {
		news := feeds.SyncHeadlines(ctx, client, options.offline, 40)
		if len(news.Items) > 0 {
			headlines = news.Items
		}
	}

	signals := feeds.BuildWire(states, 120)
	filtered := make([]model.Signal, 0, len(signals))
	for _, signal := range signals {
		if signal.Severity >= options.min {
			filtered = append(filtered, signal)
		}
	}

	brief := report.Brief{
		Generated: time.Now().UTC(),
		Version:   constants.EffectiveVersion(),
		View:      model.DefaultView(),
		Mode:      model.ModeDefault,
		Offline:   options.offline,
		Demo:      options.demo,
		Layers:    states,
		Signals:   filtered,
		Headlines: headlines,
	}

	if options.json {
		encoded, err := report.JSON(brief)
		if err != nil {
			return err
		}
		utilities.Println(string(encoded))
		return nil
	}

	if outPath != "" {
		resolved, err := report.Write(outPath, brief)
		if err != nil {
			return err
		}
		utilities.Success("Brief written: %s", resolved)
		return nil
	}

	utilities.Print(report.Markdown(brief))
	return nil
}
