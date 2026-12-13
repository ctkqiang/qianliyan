package functions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/tui"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

var globeUsage = `Usage: qianliyan globe [options]

Launch the interactive ISR console. Requires a TTY; use --once for a single
frame in scripts, or 'qianliyan demo' for synthetic data without network.

Options:
` + consoleOptionUsage() + `
  --once               render one frame and exit
  --width <24-400>     frame width (once)
  --height <10-160>    frame height (once)
  --plain              plain text frame (once)
  --ansi               force ANSI colours (once)
  --svg <path|auto>    also write an SVG snapshot

` + allLayerSummary() + `

Examples:
  qianliyan globe
  qianliyan globe --mode nvg --all
  qianliyan globe --lat 50.45 --lon 30.52 --zoom 1.6
  qianliyan globe --once --width 140 --height 42 --plain
  qianliyan globe --once --svg assets/console.svg`

// Globe implements `qianliyan globe`.
func Globe(args []string) error {
	parsed, err := parseConsoleArgs(args, false)
	if err != nil {
		return err
	}
	if parsed.Help {
		printUsage(globeUsage)
		return nil
	}
	return runConsole(parsed)
}

// runConsole is shared by globe and demo. It decides between the interactive
// App and a one-shot render without duplicating the loading logic.
func runConsole(parsed consoleArgs) error {
	options := parsed.Options
	if parsed.SVGPath != "" {
		parsed.Once = true
	}
	if parsed.Plain || parsed.ANSI {
		parsed.Once = true
	}
	if parsed.Once {
		options.NoBoot = true
		options.Once = true
		return renderOnce(options, parsed)
	}

	if !utilities.StdinIsTerminal() || !utilities.InteractiveOutput() {
		fmt.Fprintln(os.Stderr, "stdin is not a terminal; rendering one frame (use --once explicitly to silence this note)")
		options.NoBoot = true
		return renderOnce(options, parsed)
	}

	app := tui.New(options)
	return app.Run(context.Background())
}

// renderOnce loads the selected layers, renders exactly one frame and writes it
// to stdout (and optionally an SVG). It is the deterministic path used by tests,
// screenshots and CI.
func renderOnce(options model.ConsoleOptions, parsed consoleArgs) error {
	width, height := options.Width, options.Height
	if width <= 0 || height <= 0 {
		if termWidth, termHeight := utilities.TerminalSize(); termWidth > 0 && termHeight > 0 && utilities.InteractiveOutput() {
			width, height = termWidth, termHeight
		} else {
			width, height = 120, 40
		}
	}
	if width < 24 {
		width = 24
	}
	if height < 10 {
		height = 10
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	cfg := pipeline.ConfigFromOptions(options)
	client := feeds.NewClient()
	states := pipeline.SyncAll(ctx, cfg, client)

	headlines := feeds.DemoHeadlines()
	newsUpdated := time.Now().UTC()
	newsSources := 1
	newsErr := ""
	if !options.Demo {
		news := feeds.SyncHeadlines(ctx, client, options.Offline, 40)
		headlines = news.Items
		newsUpdated = news.FetchedAt
		newsSources = news.Sources
		if news.Err != nil && len(news.Items) == 0 {
			newsErr = news.Err.Error()
		}
	}

	state := tui.FrameState{
		Opts:        options,
		Layers:      states,
		View:        options.View,
		Mode:        options.Mode,
		Wire:        feeds.BuildWire(states, 60),
		Now:         time.Now().UTC(),
		Started:     time.Now().Add(-3 * time.Minute),
		Frame:       42,
		FPS:         10,
		Offline:     options.Offline,
		Demo:        options.Demo,
		InFlight:    map[model.LayerID]bool{},
		Focus:       tui.FocusGlobe,
		Boot:        false,
		Headlines:   headlines,
		NewsUpdated: newsUpdated,
		NewsSources: newsSources,
		NewsError:   newsErr,
	}
	canvas := tui.RenderFrame(state, width, height)

	if parsed.SVGPath != "" {
		resolved, err := resolveSnapshotPath(parsed.SVGPath)
		if err != nil {
			return err
		}
		title := fmt.Sprintf("%s // %s // %s", constants.CODENAME, constants.DISPLAY, time.Now().UTC().Format(time.RFC3339))
		if err := os.WriteFile(resolved, []byte(canvas.SVG(title)), constants.FILE_PERMISSION); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "svg: %s\n", resolved)
	}

	useANSI := parsed.ANSI || (!parsed.Plain && utilities.ColorEnabled())
	lines := canvas.ANSI(useANSI)
	utilities.Println(strings.Join(lines, "\n"))

	// A one-line provenance footer goes to stderr so the frame on stdout stays
	// clean enough for `diff` and golden tests.
	active, total := 0, len(states)
	for _, layer := range states {
		if layer.Healthy() {
			active++
		}
	}
	fmt.Fprintf(os.Stderr, "%s · %dx%d · %d/%d layers · AO %s\n",
		identityLine(), width, height, active, total,
		geo.FormatLatLon(model.LatLon{Lat: options.View.Lat, Lon: options.View.Lon}))
	return nil
}

func resolveSnapshotPath(requested string) (string, error) {
	if requested == "" || requested == "auto" {
		if _, err := storage.EnsureRuntimeDirs(); err != nil {
			return "", err
		}
		path, _ := storage.SnapshotPath("auto")
		return path, nil
	}
	if directory := filepath.Dir(requested); directory != "" && directory != "." {
		if err := os.MkdirAll(directory, constants.DIR_PERMISSION); err != nil {
			return "", err
		}
	}
	return requested, nil
}
