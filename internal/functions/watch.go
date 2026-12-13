package functions

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const watchUsage = `Usage: qianliyan watch [options]

Headless signal watch. Refreshes the selected layers, derives the wire and prints
new severity-3+ signals. JSON Lines with --json. No TTY required.

Options:
  --interval <sec>     refresh cadence (default 120, minimum 30)
  --min-severity <1-5> alert cutoff (default 3)
  --once               one sweep and exit
  --json               JSON Lines output
  --offline            cached data only
  --demo               synthetic data
  --all / --layers     layer selection
  --bell               terminal bell per new signal

Examples:
  qianliyan watch --once --min-severity 4
  qianliyan watch --interval 300 --json | tee signals.jsonl
  qianliyan watch --demo --once --min-severity 1`

// Watch implements `qianliyan watch`.
func Watch(args []string) error {
	options, err := parseProbeOptions(args, 60*time.Second)
	if err != nil {
		return err
	}
	if options.help {
		printUsage(watchUsage)
		return nil
	}
	if options.interval <= 0 {
		options.interval = 120 * time.Second
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	seen := map[string]int{}
	first := true
	encoder := json.NewEncoder(os.Stdout)

	for {
		sweepCtx, cancel := context.WithTimeout(ctx, options.timeout)
		states := pipeline.SyncAll(sweepCtx, options.config(), feeds.NewClient())
		cancel()

		wire := feeds.BuildWire(states, 200)
		if first && !options.json {
			mode := "LIVE"
			if options.demo {
				mode = "DEMO"
			} else if options.offline {
				mode = "OFFLINE"
			}
			fmt.Fprintf(os.Stderr, "# qianliyan watch · min S%d · %s · every %s\n", options.min, mode, intervalLabel(options.interval))
			active := 0
			for _, state := range states {
				if state.Healthy() {
					active++
				}
			}
			fmt.Fprintf(os.Stderr, "# %d/%d layers healthy · %d wire signals\n", active, len(states), len(wire))
			first = false
		}

		for _, signal := range wire {
			if signal.Severity < options.min {
				continue
			}
			if previous, ok := seen[signal.EntityID]; ok && previous >= signal.Severity {
				continue
			}
			seen[signal.EntityID] = signal.Severity
			if signal.Time.IsZero() {
				signal.Time = time.Now().UTC()
			}
			if options.json {
				_ = encoder.Encode(signal)
			} else {
				fmt.Printf("%s  %-4s  S%d  %s\n",
					signal.Time.UTC().Format(time.RFC3339), signal.Code, signal.Severity, signal.Text)
			}
			if options.bell {
				fmt.Print("\a")
			}
		}

		if options.once {
			return nil
		}

		timer := time.NewTimer(options.interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return utilities.ErrInterrupted
		case <-timer.C:
		}
	}
}

// intervalLabel keeps the watch header stable ("2m", not "2m0s").
func intervalLabel(value time.Duration) string {
	if value%time.Minute == 0 {
		return fmt.Sprintf("%dm", int(value.Minutes()))
	}
	return value.String()
}
