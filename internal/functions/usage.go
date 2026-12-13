package functions

import (
	"fmt"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Usage is the bare-run help screen. It answers three questions immediately:
// what this is, what to type next, and where the data comes from.
func Usage() {
	utilities.Println()
	utilities.Heading("QIANLIYAN // 千里眼", constants.TAGLINE)
	utilities.Printf("  %s\n", utilities.Bold("Usage: qianliyan <command> [options]"))
	utilities.Printf("  %s\n", utilities.Dim("       qianliyan help <command>"))
	utilities.Printf("  %s\n", utilities.Dim("A terminal-native geospatial ISR console with a tactical HUD."))
	utilities.Printf("  %s\n", utilities.Dim("Live aircraft, satellites, earthquakes, hazards, weather, conflicts, bases,"))
	utilities.Printf("  %s\n", utilities.Dim("ports, cameras, airports and no-go zones on one orthographic globe."))
	utilities.Println()

	groups := []struct {
		Title    string
		Commands []string
	}{
		{"CONSOLE", []string{
			"globe      launch the interactive command deck",
			"demo       launch with synthetic data (no network)",
		}},
		{"INTELLIGENCE", []string{
			"layers     sensor catalogue with live counts",
			"feeds      probe every source and report latency",
			"news       world RSS/Atom headline wire",
			"brief      export a Markdown/JSON ISR brief",
			"watch      headless severity-3+ signal watch",
		}},
		{"SYSTEM", []string{
			"theme      list or preview shader palettes",
			"cache      inspect or clear the layer cache",
			"man        read the embedded manual pages",
			"version    build, platform and data directory",
			"help       this screen, or help <command>",
		}},
	}

	for _, group := range groups {
		utilities.Heading(group.Title, "")
		for _, line := range group.Commands {
			fields := splitCommandLine(line)
			utilities.Printf("    %s %s\n",
				utilities.Paint(utilities.PadRight(fields[0], 10), constants.ColorCyan),
				fields[1])
		}
	}

	utilities.Heading("QUICK START", "")
	utilities.Code("qianliyan globe")
	utilities.Code("qianliyan globe --mode nvg --all")
	utilities.Code("qianliyan demo --once --width 140 --height 42")
	utilities.Code("qianliyan layers --offline")
	utilities.Code("qianliyan news --limit 10 --category CONFLICT")
	utilities.Code("qianliyan brief --out auto")
	utilities.Code("qianliyan watch --min-severity 4")
	utilities.Println()

	utilities.Heading("DATA POLICY", "")
	utilities.Printf("  %s\n", utilities.Dim("Public open-source feeds only. Coordinates are display-grade,"))
	utilities.Printf("  %s\n", utilities.Dim("not targeting-grade. Live layers fall back to cache and say so."))
	utilities.Printf("  %s %s\n", utilities.Dim("Runtime:"), storage.Runtime().Root)
	utilities.Printf("  %s %s\n", utilities.Dim("Manual:"), utilities.Cyan("qianliyan man"))
	utilities.Println()
}

func splitCommandLine(line string) [2]string {
	for index, char := range line {
		if char == ' ' {
			// Collapse the padding between the command and its description.
			rest := line[index:]
			for len(rest) > 1 && rest[0] == ' ' {
				rest = rest[1:]
			}
			return [2]string{line[:index], rest}
		}
	}
	return [2]string{line, ""}
}

func consoleOptionUsage() string {
	return `  --lat <deg>          camera latitude           (default 24)
  --lon <deg>          camera longitude          (default 45)
  --zoom <0.7-4>       globe magnification        (default 0.95)
  --mode <name>        combat|nvg|flir|crt|god|surv
  --layers <list>      enable only these layers (comma separated)
  --all                enable every layer
  --offline            cache only; no network
  --demo               synthetic data; no network
  --no-boot            skip the acquisition sequence
  --duration <sec>     auto-quit after N seconds
  --bell               ring on new severity-5 events
  --seed <int>         synthetic data seed (demo)`
}

func allLayerSummary() string {
	parts := make([]string, 0, len(model.DefaultLayers()))
	for _, def := range model.DefaultLayers() {
		parts = append(parts, fmt.Sprintf("%s(%s)", def.ID, def.Short))
	}
	return "  layers: " + utilities.JoinNonEmpty(", ", parts...)
}
