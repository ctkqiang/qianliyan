// Package man embeds the manual pages. Pages are Markdown so they render
// acceptably in a terminal and stay readable in the repository.
package man

import (
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed pages/*.md
var pages embed.FS

// Page is one manual entry.
type Page struct {
	Name    string
	Summary string
}

var summaries = map[string]string{
	"globe":   "interactive ISR console and key bindings",
	"demo":    "offline synthetic data for screenshots and drills",
	"layers":  "sensor catalogue, statuses and track counts",
	"feeds":   "source health probe with latency and cache state",
	"brief":   "export the current picture as Markdown or JSON",
	"watch":   "headless signal watch for servers and cron",
	"cache":   "inspect, show or clear cached layer payloads",
	"theme":   "list and preview the six shader palettes",
	"keys":    "full keyboard map",
	"install": "build, install and platform notes",
}

// Index returns pages in stable alphabetical order.
func Index() []Page {
	entries, err := pages.ReadDir("pages")
	if err != nil {
		return nil
	}
	list := make([]Page, 0, len(entries))
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".md")
		summary := summaries[name]
		if summary == "" {
			summary = "manual page"
		}
		list = append(list, Page{Name: name, Summary: summary})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list
}

// Read returns one page's body.
func Read(name string) (string, error) {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "", fmt.Errorf("empty page name")
	}
	raw, err := pages.ReadFile("pages/" + name + ".md")
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(raw), "\n") + "\n", nil
}

// MustRead is for compiled-in references that cannot reasonably fail.
func MustRead(name string) string {
	page, err := Read(name)
	if err != nil {
		return "manual page unavailable: " + name
	}
	return page
}
