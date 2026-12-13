package functions

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/tui"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const themeUsage = `Usage: qianliyan theme [name] [options]

List the six shader palettes, or render a demo frame in one of them.

Options:
  --width <24-400>     preview width (default 110)
  --height <10-160>    preview height (default 34)
  --plain              plain text preview
  --ansi               force ANSI colours
  --all                include every layer in the preview

Examples:
  qianliyan theme
  qianliyan theme nvg
  qianliyan theme flir --width 120 --height 36`

// Theme implements `qianliyan theme`.
func Theme(args []string) error {
	name := ""
	width, height := 110, 34
	plain, ansi := false, false
	all := true

	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch arg {
		case "-h", "--help":
			printUsage(themeUsage)
			return nil
		case "--plain":
			plain = true
		case "--ansi":
			ansi = true
		case "--all":
			all = true
		case "--width":
			if index+1 >= len(args) {
				return fmt.Errorf("--width needs a value")
			}
			index++
			value, err := strconv.Atoi(args[index])
			if err != nil || value < 24 || value > 400 {
				return fmt.Errorf("--width must be between 24 and 400")
			}
			width = value
		case "--height":
			if index+1 >= len(args) {
				return fmt.Errorf("--height needs a value")
			}
			index++
			value, err := strconv.Atoi(args[index])
			if err != nil || value < 10 || value > 160 {
				return fmt.Errorf("--height must be between 10 and 160")
			}
			height = value
		default:
			if len(arg) > 0 && arg[0] == '-' {
				return fmt.Errorf("unknown option %s", arg)
			}
			if name != "" {
				return fmt.Errorf("theme takes one name")
			}
			name = arg
		}
	}

	if name == "" {
		utilities.Heading("SHADER PALETTES", "six visual modes · same data, different war")
		rows := make([][]string, 0, len(model.DisplayModes))
		for _, mode := range model.DisplayModes {
			theme := tui.ThemeFor(mode)
			rows = append(rows, []string{
				utilities.Hex("████", theme.Accent),
				string(mode),
				theme.Label,
				theme.Tagline,
				theme.Accent + " / " + theme.BG,
			})
		}
		utilities.ColoredTable("", []string{"", "MODE", "LABEL", "CHARACTER", "ACCENT / BACKGROUND"},
			[]func(string) string{nil, utilities.Bold, nil, utilities.Dim, utilities.Dim}, rows)
		utilities.Println()
		utilities.Printf("  %s\n", utilities.Dim("Preview a mode:  qianliyan theme nvg"))
		return nil
	}

	mode, err := parseDisplayMode(name)
	if err != nil {
		return err
	}

	options := model.ConsoleOptions{
		View: model.DefaultView(), Mode: mode, Demo: true, Offline: true,
		NoBoot: true, Once: true, Seed: 1,
	}
	if all {
		options.Layers = allLayerIDs()
	}
	cfg := pipeline.Config{Demo: true, EnableAll: all, Seed: 1, Enabled: options.Layers}
	states := pipeline.SyncAll(context.Background(), cfg, nil)
	state := tui.FrameState{
		Opts: options, Layers: states, View: options.View, Mode: mode,
		Wire: nil, Now: time.Now().UTC(), Started: time.Now().Add(-2 * time.Minute),
		Frame: 42, FPS: 10, InFlight: map[model.LayerID]bool{}, Boot: false,
		Headlines: feeds.DemoHeadlines(), NewsUpdated: time.Now().UTC(), NewsSources: 1,
	}
	canvas := tui.RenderFrame(state, width, height)
	useANSI := ansi || (!plain && utilities.ColorEnabled())
	utilities.Println(joinLines(canvas.ANSI(useANSI)))
	return nil
}

// joinLines is a local helper to avoid importing strings twice in this file.
func joinLines(lines []string) string {
	result := ""
	for index, line := range lines {
		if index > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}
