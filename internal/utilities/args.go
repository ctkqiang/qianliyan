package utilities

import (
	"fmt"
	"os"
	"sort"
)

// CommandFunction is the signature every subcommand implements.
type CommandFunction func(args []string) error

var (
	commandRegistry = map[string]CommandFunction{}
	usageHandler    func()
)

// RegisterCommand adds a subcommand. The registry is the single source of
// truth: app wiring and `help` both read from it.
func RegisterCommand(name string, handler CommandFunction) {
	commandRegistry[name] = handler
}

// SetUsageHandler installs the bare-run help screen. app sets it before
// dispatch so utilities stays free of a functions dependency.
func SetUsageHandler(handler func()) { usageHandler = handler }

// CommandNames returns registered commands in stable order.
func CommandNames() []string {
	names := make([]string, 0, len(commandRegistry))
	for name := range commandRegistry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Dispatch runs a named command and returns its error. Unknown names produce a
// typed usage error instead of silently doing nothing.
func Dispatch(name string, args []string) error {
	if name == "" {
		if usageHandler != nil {
			usageHandler()
			return nil
		}
		return fmt.Errorf("no command given")
	}
	handler, ok := commandRegistry[name]
	if !ok {
		return fmt.Errorf("unknown function: %s", name)
	}
	return handler(args)
}

// ArgumentsHandlerWithArgs is the process dispatcher. It prints the command
// error and exits non-zero; commands themselves never call os.Exit so they
// remain testable.
func ArgumentsHandlerWithArgs(args []string) {
	if len(args) == 0 {
		if usageHandler != nil {
			usageHandler()
		}
		return
	}

	if err := Dispatch(args[0], args[1:]); err != nil {
		Error("%v", err)
		os.Exit(1)
	}
}
