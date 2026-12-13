// Package app assembles the command registry and process startup. Both install
// paths (repository root and cmd/qianliyan) share this logic so their command
// sets cannot drift.
package app

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/functions"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// commandHandlers is the single registration table. Adding a command means one
// line here plus its usage constant and manual page.
var commandHandlers = map[string]utilities.CommandFunction{
	"globe":   functions.Globe,
	"demo":    functions.Demo,
	"layers":  functions.Layers,
	"feeds":   functions.Feeds,
	"news":    functions.News,
	"brief":   functions.Brief,
	"watch":   functions.Watch,
	"cache":   functions.Cache,
	"theme":   functions.Theme,
	"man":     functions.Man,
	"version": functions.Version,
	"help":    functions.Help,
}

// bannerCommands get the decorative banner on an interactive terminal. The
// machine-oriented commands (brief, watch) and the TUI commands are excluded so
// their output stays clean.
var bannerCommands = map[string]bool{
	"help": true, "version": true, "layers": true, "feeds": true,
	"news": true, "cache": true, "theme": true, "man": true,
}

func init() {
	for name, handler := range commandHandlers {
		utilities.RegisterCommand(name, handler)
	}
	utilities.SetUsageHandler(functions.Usage)
}

// Run is the process entry point: init logging, strip global flags, choose the
// banner policy and dispatch. Global flags are accepted anywhere on the command
// line because operators type them at the end as often as the start.
func Run() {
	utilities.Init(constants.LevelInfo)

	args := os.Args[1:]
	cleaned := make([]string, 0, len(args))
	verbose := false
	noColor := false

	for _, argument := range args {
		switch argument {
		case "--verbose", "-v":
			verbose = true
		case "--no-color", "--no-colour":
			noColor = true
		default:
			cleaned = append(cleaned, argument)
		}
	}
	if verbose {
		utilities.SetVerbose(true)
	}
	if noColor {
		_ = os.Setenv("NO_COLOR", "1")
	}

	command := ""
	if len(cleaned) > 0 {
		command = strings.ToLower(cleaned[0])
	}

	if command == "--version" || command == "-V" || command == "-version" {
		if err := functions.Version(nil); err != nil {
			utilities.Error("%v", err)
			os.Exit(1)
		}
		return
	}

	if command == "" || command == "--help" || command == "-h" {
		utilities.ClearScreen()
		if utilities.InteractiveOutput() {
			functions.PrintBanner()
		}
		functions.Usage()
		return
	}

	if command == "version" {
		// Version gets a banner only in an interactive terminal and only when
		// JSON was not requested; `version --json` must stay parseable.
		if utilities.InteractiveOutput() && bannerCommands[command] && !containsFlag(cleaned[1:], "--json") {
			functions.PrintBanner()
		}
		if err := functions.Version(cleaned[1:]); err != nil {
			utilities.Error("%v", err)
			os.Exit(1)
		}
		return
	}

	if utilities.InteractiveOutput() && bannerCommands[command] &&
		!containsHelp(cleaned[1:]) && !containsFlag(cleaned[1:], "--json") {
		utilities.ClearScreen()
		functions.PrintBanner()
	}

	if err := utilities.Dispatch(command, cleaned[1:]); err != nil {
		if errors.Is(err, utilities.ErrInterrupted) {
			os.Exit(constants.ExitInterrupt)
		}
		utilities.Error("%v", err)
		fmt.Fprintf(os.Stderr, "  %s\n", utilities.Dim("Run `qianliyan help` for the command list."))
		os.Exit(1)
	}
}

// containsHelp skips the banner when the user asked for a command's usage; the
// usage text is the useful output and should start at the top of the screen.
func containsHelp(args []string) bool {
	for _, argument := range args {
		if argument == "--help" || argument == "-h" {
			return true
		}
	}
	return false
}

// containsFlag reports whether a command argument list includes a flag. It is
// used to keep machine-readable output free of decorative banners.
func containsFlag(args []string, flag string) bool {
	for _, argument := range args {
		if argument == flag || strings.HasPrefix(argument, flag+"=") {
			return true
		}
	}
	return false
}
