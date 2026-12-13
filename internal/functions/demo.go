package functions

import "github.com/ctkqiang/qianliyan/internal/utilities"

var demoUsage = `Usage: qianliyan demo [options]

Run the console entirely on synthetic data. No network, no cache, no keys.
Every record is labelled DEMO. When stdout is not a TTY, one frame is rendered
and printed automatically.

Options:
` + consoleOptionUsage() + `
  --once               render one frame and exit
  --width <24-400>     frame width
  --height <10-160>    frame height
  --plain / --ansi     force plain text or colours
  --svg <path|auto>    also write an SVG snapshot

Examples:
  qianliyan demo
  qianliyan demo --mode flir --all
  qianliyan demo --once --width 132 --height 40 --plain
  qianliyan demo --once --svg assets/demo.svg`

// Demo implements `qianliyan demo`.
func Demo(args []string) error {
	parsed, err := parseConsoleArgs(args, true)
	if err != nil {
		return err
	}
	if parsed.Help {
		printUsage(demoUsage)
		return nil
	}
	// A command called demo must never touch the network, even if the operator
	// also passed --live by habit.
	parsed.Options.Demo = true
	parsed.Options.Offline = true
	if !utilities.InteractiveOutput() {
		parsed.Once = true
	}
	return runConsole(parsed)
}
