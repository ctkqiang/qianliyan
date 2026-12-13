package functions

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

const newsUsage = `Usage: qianliyan news [options]

Read the world news wire: RSS/Atom headlines from BBC World, Al Jazeera,
NPR World, UN News, DW World and ReliefWeb. Headlines are text intelligence,
not geolocated map markers.

Options:
  --limit <n>          number of headlines (default 20, max 100)
  --source <name>      filter by source substring
  --category <name>    CONFLICT, DISASTER, CYBER, POLITICAL, ECONOMY, HUMANITARIAN, WORLD
  --urls               include article links in the table
  --offline            use the cached headline envelope
  --demo               synthetic demo wire, no network
  --json               machine-readable envelope
  --help               this screen

Examples:
  qianliyan news
  qianliyan news --limit 10 --category CONFLICT
  qianliyan news --demo --json
  qianliyan news --offline --urls`

type newsReport struct {
	FetchedAt time.Time        `json:"fetched_at"`
	FromCache bool             `json:"from_cache"`
	Sources   int              `json:"sources"`
	Demo      bool             `json:"demo"`
	Items     []model.Headline `json:"items"`
}

// News implements `qianliyan news`.
func News(args []string) error {
	limit := 20
	jsonOutput := false
	offline := false
	demo := false
	showURLs := false
	sourceFilter := ""
	categoryFilter := ""

	for index := 0; index < len(args); index++ {
		name, inline, hasInline := splitFlag(args[index])
		value := func() (string, error) {
			if hasInline {
				return inline, nil
			}
			if index+1 >= len(args) {
				return "", fmt.Errorf("%s needs a value", name)
			}
			index++
			return args[index], nil
		}
		switch name {
		case "-h", "--help":
			printUsage(newsUsage)
			return nil
		case "--json":
			jsonOutput = true
		case "--offline":
			offline = true
		case "--demo":
			demo = true
			offline = true
		case "--urls":
			showURLs = true
		case "--limit":
			raw, err := value()
			if err != nil {
				return err
			}
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > 100 {
				return fmt.Errorf("--limit must be between 1 and 100")
			}
			limit = parsed
		case "--source":
			raw, err := value()
			if err != nil {
				return err
			}
			sourceFilter = strings.ToLower(strings.TrimSpace(raw))
		case "--category":
			raw, err := value()
			if err != nil {
				return err
			}
			categoryFilter = strings.ToUpper(strings.TrimSpace(raw))
		default:
			if strings.HasPrefix(name, "-") {
				return fmt.Errorf("unknown option %s", name)
			}
			return fmt.Errorf("unexpected argument %q", args[index])
		}
	}

	result := model.HeadlineResult{FetchedAt: time.Now().UTC()}
	if demo {
		result.Items = feeds.DemoHeadlines()
		result.Sources = 1
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		result = feeds.SyncHeadlines(ctx, feeds.NewClient(), offline, 120)
	}

	items := make([]model.Headline, 0, len(result.Items))
	for _, item := range result.Items {
		if sourceFilter != "" && !strings.Contains(strings.ToLower(item.Source), sourceFilter) {
			continue
		}
		if categoryFilter != "" && strings.ToUpper(item.Category) != categoryFilter {
			continue
		}
		items = append(items, item)
	}
	sources := result.Sources
	if sources < 1 {
		sources = len(feeds.NewsSources)
	}
	items = feeds.SelectHeadlines(items, limit, sources)
	if len(items) > limit {
		items = items[:limit]
	}
	if len(items) == 0 {
		if result.Err != nil {
			return result.Err
		}
		return fmt.Errorf("no headlines matched the filters")
	}

	if jsonOutput {
		report := newsReport{
			FetchedAt: result.FetchedAt, FromCache: result.FromCache,
			Sources: result.Sources, Demo: demo, Items: items,
		}
		encoded, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		utilities.Println(string(encoded))
		return nil
	}

	headers := []string{"TIME", "SOURCE", "CATEGORY", "HEADLINE"}
	if showURLs {
		headers = append(headers, "URL")
	}
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		when := utilities.FormatHeadlineTime(item.Published)
		row := []string{when, item.Source, item.Category, item.Title}
		if showURLs {
			row = append(row, item.URL)
		}
		rows = append(rows, row)
	}

	mode := "LIVE"
	switch {
	case demo:
		mode = "DEMO"
	case result.FromCache:
		mode = "CACHED"
	case offline:
		mode = "OFFLINE"
	}
	utilities.Heading("WORLD NEWS WIRE", fmt.Sprintf("%d headlines · %s", len(items), mode))
	colorizers := []func(string) string{
		utilities.Dim,
		utilities.Bold,
		func(value string) string {
			switch strings.ToUpper(value) {
			case "CONFLICT":
				return utilities.Red(value)
			case "DISASTER":
				return utilities.Yellow(value)
			case "CYBER":
				return utilities.Cyan(value)
			case "HUMANITARIAN":
				return utilities.Blue(value)
			case "POLITICAL":
				return utilities.Cyan(value)
			case "ECONOMY":
				return utilities.Green(value)
			default:
				return utilities.Dim(value)
			}
		},
		nil,
	}
	if showURLs {
		colorizers = append(colorizers, utilities.Dim)
	}
	utilities.ColoredTable("", headers, colorizers, rows)

	updated := "—"
	if !result.FetchedAt.IsZero() {
		updated = utilities.FormatAge(time.Since(result.FetchedAt)) + " ago"
	}
	utilities.Println()
	utilities.KeyValues([]utilities.KeyValue{
		{Key: "Sources", Value: fmt.Sprintf("%d configured · %d responded", len(feeds.NewsSources), result.Sources)},
		{Key: "Updated", Value: updated},
		{Key: "Cache", Value: fmt.Sprintf("%t", result.FromCache)},
	})
	if result.Err != nil {
		utilities.Warn("news degraded: %v", result.Err)
	}
	return nil
}
