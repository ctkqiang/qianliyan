package functions

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/man"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const helpUsage = `Usage: qianliyan help [topic]

Show the command overview, or the manual entry for a topic.

Topics:
  globe, demo, layers, feeds, brief, watch, cache, theme, keys, install`

// Help implements `qianliyan help [topic]`.
func Help(args []string) error {
	if len(args) == 0 {
		Usage()
		return nil
	}
	if len(args) > 1 {
		return fmt.Errorf("help takes a single topic")
	}

	topic := strings.ToLower(strings.TrimSpace(args[0]))
	if topic == "help" {
		printUsage(helpUsage)
		return nil
	}

	if page, err := man.Read(topic); err == nil {
		utilities.Println(page)
		return nil
	}

	switch topic {
	case "globe":
		printUsage(globeUsage)
	case "demo":
		printUsage(demoUsage)
	case "layers":
		printUsage(layersUsage)
	case "feeds":
		printUsage(feedsUsage)
	case "brief":
		printUsage(briefUsage)
	case "watch":
		printUsage(watchUsage)
	case "cache":
		printUsage(cacheUsage)
	case "theme":
		printUsage(themeUsage)
	case "version":
		printUsage(versionUsage)
	case "man":
		utilities.Heading("MANUAL", "embedded pages")
		utilities.Printf("  %s\n", utilities.Dim("Usage: qianliyan man [page]"))
		for _, page := range man.Index() {
			utilities.Printf("    %s %s\n", utilities.Cyan(utilities.PadRight(page.Name, 10)), page.Summary)
		}
	case "install", "installation":
		utilities.Println(man.MustRead("install"))
	default:
		names := make([]string, 0, len(man.Index())+2)
		for _, page := range man.Index() {
			names = append(names, page.Name)
		}
		names = append(names, "help", "version")
		sort.Strings(names)
		return fmt.Errorf("unknown help topic %q (available: %s)", topic, strings.Join(names, ", "))
	}
	return nil
}

func printUsage(text string) {
	utilities.Println(strings.TrimRight(text, "\n"))
}

func organizationName() string {
	return constants.DeveloperMetadata.Organisation
}
