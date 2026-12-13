package feeds

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
)

// World news wire.
//
// Headlines are a text stream, not a map layer. A dateline is not a precise
// coordinate, so the console never invents a marker for an article. The layer
// map and the news wire are deliberately separate surfaces.

type newsSource struct {
	Name string
	URL  string
}

var NewsSources = []newsSource{
	{Name: "BBC World", URL: "https://feeds.bbci.co.uk/news/world/rss.xml"},
	{Name: "Al Jazeera", URL: "https://www.aljazeera.com/xml/rss/all.xml"},
	{Name: "NPR World", URL: "https://feeds.npr.org/1004/rss.xml"},
	{Name: "UN News", URL: "https://news.un.org/feed/subscribe/en/news/all/rss.xml"},
	{Name: "DW World", URL: "https://rss.dw.com/rdf/rss-en-world"},
	{Name: "ReliefWeb", URL: "https://reliefweb.int/updates/rss.xml"},
}

type rssDocument struct {
	Channel struct {
		Items []rssEntry `xml:"item"`
	} `xml:"channel"`
	Items []rssEntry `xml:"item"`
}

type rssEntry struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	Description string   `xml:"description"`
	PubDate     string   `xml:"pubDate"`
	Date        string   `xml:"date"`
	DCDate      string   `xml:"http://purl.org/dc/elements/1.1/ date"`
	Updated     string   `xml:"updated"`
	GUID        string   `xml:"guid"`
	Categories  []string `xml:"category"`
}

type atomDocument struct {
	Entries []struct {
		Title     string `xml:"title"`
		Summary   string `xml:"summary"`
		Content   string `xml:"content"`
		Updated   string `xml:"updated"`
		Published string `xml:"published"`
		Links     []struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

// FetchHeadlines pulls every configured RSS/Atom source concurrently. A source
// failure is tolerated as long as at least one source returns items; the count
// of successful sources is returned for the UI status line.
func FetchHeadlines(ctx context.Context, client *http.Client, limit int) ([]model.Headline, int, error) {
	if limit <= 0 {
		limit = 120
	}
	type sourceResult struct {
		items []model.Headline
		err   error
	}
	results := make(chan sourceResult, len(NewsSources))
	var waitGroup sync.WaitGroup
	semaphore := make(chan struct{}, 4)

	for _, source := range NewsSources {
		waitGroup.Add(1)
		go func(source newsSource) {
			defer waitGroup.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			body, err := get(ctx, client, source.URL, 12*time.Second,
				"application/rss+xml, application/atom+xml, application/xml, text/xml")
			if err != nil {
				results <- sourceResult{err: fmt.Errorf("%s: %w", source.Name, err)}
				return
			}
			items := parseNewsFeed(body, source.Name)
			if len(items) == 0 {
				results <- sourceResult{err: fmt.Errorf("%s: no parsable items", source.Name)}
				return
			}
			results <- sourceResult{items: items}
		}(source)
	}
	waitGroup.Wait()
	close(results)

	merged := make([]model.Headline, 0, 256)
	successful := 0
	var firstErr error
	for result := range results {
		if result.err != nil {
			if firstErr == nil {
				firstErr = result.err
			}
			continue
		}
		successful++
		merged = append(merged, result.items...)
	}
	if successful == 0 {
		return nil, 0, firstErr
	}
	merged = finalizeHeadlines(merged, 0)
	return SelectHeadlines(merged, limit, successful), successful, nil
}

// SelectHeadlines prevents one fast-updating publisher from occupying the
// whole wire. Each source gets a soft quota, then leftover slots are filled by
// recency.
func SelectHeadlines(items []model.Headline, limit, sources int) []model.Headline {
	if limit <= 0 {
		limit = 120
	}
	if sources < 1 {
		sources = 1
	}
	quota := limit / sources
	if quota < 1 {
		quota = 1
	}
	perSource := make(map[string]int, sources)
	selected := make([]model.Headline, 0, limit)
	skipped := make([]model.Headline, 0, len(items))

	for _, item := range items {
		if len(selected) >= limit {
			break
		}
		if perSource[item.Source] >= quota {
			skipped = append(skipped, item)
			continue
		}
		perSource[item.Source]++
		selected = append(selected, item)
	}
	for _, item := range skipped {
		if len(selected) >= limit {
			break
		}
		selected = append(selected, item)
	}
	sort.SliceStable(selected, func(i, j int) bool {
		if selected[i].Published.IsZero() != selected[j].Published.IsZero() {
			return !selected[i].Published.IsZero()
		}
		if !selected[i].Published.Equal(selected[j].Published) {
			return selected[i].Published.After(selected[j].Published)
		}
		return selected[i].Title < selected[j].Title
	})
	return selected
}

func finalizeHeadlines(items []model.Headline, limit int) []model.Headline {
	seen := make(map[string]struct{}, len(items))
	kept := make([]model.Headline, 0, len(items))
	for _, item := range items {
		title := strings.TrimSpace(item.Title)
		if title == "" {
			continue
		}
		key := strings.ToLower(strings.Join(strings.Fields(title), " "))
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		item.Title = truncateRunes(title, 180)
		item.Summary = truncateRunes(item.Summary, 220)
		kept = append(kept, item)
	}
	sort.SliceStable(kept, func(i, j int) bool {
		if kept[i].Published.IsZero() != kept[j].Published.IsZero() {
			return !kept[i].Published.IsZero()
		}
		if !kept[i].Published.Equal(kept[j].Published) {
			return kept[i].Published.After(kept[j].Published)
		}
		return kept[i].Title < kept[j].Title
	})
	if limit > 0 && len(kept) > limit {
		kept = kept[:limit]
	}
	return kept
}

// SyncHeadlines fetches live news, caches it, and falls back to the last good
// envelope. It mirrors the map feed cache semantics so the TUI never blanks the
// wire during a network outage.
func SyncHeadlines(ctx context.Context, client *http.Client, offline bool, limit int) model.HeadlineResult {
	result := model.HeadlineResult{FetchedAt: time.Now().UTC()}

	if !offline {
		items, sources, err := FetchHeadlines(ctx, client, limit)
		result.Sources = sources
		if err == nil && len(items) > 0 {
			result.Items = items
			result.FetchedAt = time.Now().UTC()
			_ = storage.WriteHeadlines(storage.HeadlineEnvelope{FetchedAt: result.FetchedAt, Items: items})
			return result
		}
		if err == nil {
			err = fmt.Errorf("news sources returned no items")
		}
		result.Err = err
	}

	envelope, cacheErr := storage.ReadHeadlines()
	if cacheErr == nil && len(envelope.Items) > 0 {
		result.Items = envelope.Items
		result.FetchedAt = envelope.FetchedAt
		result.FromCache = true
		if result.Err == nil {
			result.Err = fmt.Errorf("offline: showing cached headlines from %s", envelope.FetchedAt.UTC().Format(time.RFC3339))
		}
		return result
	}
	if result.Err == nil {
		if offline {
			result.Err = fmt.Errorf("offline and no cached headlines")
		} else {
			result.Err = fmt.Errorf("no live headlines and no cache")
		}
	}
	return result
}

func parseNewsFeed(data []byte, source string) []model.Headline {
	clean := []byte(strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff")))
	if len(clean) == 0 {
		return nil
	}

	var rss rssDocument
	if err := xml.Unmarshal(clean, &rss); err == nil {
		entries := append([]rssEntry{}, rss.Channel.Items...)
		entries = append(entries, rss.Items...)
		if len(entries) > 0 {
			return headlinesFromRSS(entries, source)
		}
	}

	var atom atomDocument
	if err := xml.Unmarshal(clean, &atom); err == nil && len(atom.Entries) > 0 {
		items := make([]model.Headline, 0, len(atom.Entries))
		for _, entry := range atom.Entries {
			title := cleanNewsText(entry.Title)
			if title == "" {
				continue
			}
			link := ""
			for _, candidate := range entry.Links {
				if candidate.Href != "" {
					link = candidate.Href
					break
				}
			}
			published := parseNewsTime(entry.Published, entry.Updated)
			category, severity := classifyHeadline(title, entry.Summary+" "+entry.Content, source)
			items = append(items, model.Headline{
				Title: title, Source: source, URL: strings.TrimSpace(link),
				Category: category, Summary: cleanNewsText(entry.Summary + " " + entry.Content),
				Published: published, Severity: severity,
			})
		}
		return items
	}
	return nil
}

func headlinesFromRSS(entries []rssEntry, source string) []model.Headline {
	items := make([]model.Headline, 0, len(entries))
	for _, entry := range entries {
		title := cleanNewsText(entry.Title)
		if title == "" {
			continue
		}
		link := strings.TrimSpace(entry.Link)
		if link == "" && strings.HasPrefix(strings.TrimSpace(entry.GUID), "http") {
			link = strings.TrimSpace(entry.GUID)
		}
		summary := cleanNewsText(entry.Description)
		published := parseNewsTime(entry.PubDate, entry.Date, entry.DCDate, entry.Updated)
		category, severity := classifyHeadline(title, summary, source)
		items = append(items, model.Headline{
			Title: title, Source: source, URL: link, Category: category,
			Summary: summary, Published: published, Severity: severity,
		})
	}
	return items
}

var (
	tagPattern  = regexp.MustCompile(`<[^>]*>`)
	ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
)

func cleanNewsText(raw string) string {
	text := html.UnescapeString(raw)
	text = tagPattern.ReplaceAllString(text, " ")
	text = ansiPattern.ReplaceAllString(text, "")
	text = strings.Map(func(char rune) rune {
		switch {
		case char == '\n' || char == '\r' || char == '\t':
			return ' '
		case char < 32 || char == 127:
			return -1
		}
		return char
	}, text)
	return strings.Join(strings.Fields(text), " ")
}

func parseNewsTime(values ...string) time.Time {
	layouts := []string{
		time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822, time.RFC3339,
		"Mon, 2 Jan 2006 15:04:05 -0700", "Mon, 2 Jan 2006 15:04:05 MST",
		"2006-01-02T15:04:05Z", "2006-01-02 15:04:05", "2 Jan 2006 15:04:05",
	}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		for _, layout := range layouts {
			if parsed, err := time.Parse(layout, value); err == nil {
				return parsed.UTC()
			}
		}
	}
	return time.Time{}
}

var headlineKeywords = map[string][]string{
	"CONFLICT": {
		"war", "warfare", "strike", "attack", "military", "troop", "missile", "bomb",
		"conflict", "ceasefire", "offensive", "insurgent", "insurgency", "clash", "shelling",
	},
	"DISASTER": {
		"earthquake", "quake", "flood", "storm", "hurricane", "cyclone", "typhoon",
		"wildfire", "volcano", "volcanic", "tsunami", "drought", "landslide", "eruption",
	},
	"CYBER": {
		"cyber", "ransomware", "hack", "hacked", "breach", "malware", "phishing", "outage",
	},
	"POLITICAL": {
		"election", "protest", "coup", "parliament", "sanction", "diplomatic", "summit",
		"president", "minister", "government", "opposition", "vote",
	},
	"ECONOMY": {
		"market", "economy", "inflation", "trade", "tariff", "oil", "stock", "bank",
	},
}

func classifyHeadline(title, summary, source string) (string, int) {
	text := " " + strings.ToLower(title+" "+summary+" ") + " "
	order := []string{"DISASTER", "CONFLICT", "CYBER", "POLITICAL", "ECONOMY"}
	for _, category := range order {
		for _, keyword := range headlineKeywords[category] {
			if keywordInText(text, keyword) {
				switch category {
				case "CONFLICT", "DISASTER", "CYBER":
					return category, 3
				case "POLITICAL":
					return category, 2
				default:
					return category, 1
				}
			}
		}
	}
	if source == "ReliefWeb" {
		return "HUMANITARIAN", 2
	}
	return "WORLD", 1
}

func keywordInText(text, keyword string) bool {
	for _, field := range strings.FieldsFunc(text, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char)
	}) {
		if field == keyword || strings.TrimSuffix(field, "s") == keyword {
			return true
		}
	}
	return false
}

func truncateRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}

// DemoHeadlines gives the TUI and `news --demo` a deterministic wire without
// touching the network. The source label makes the synthetic origin obvious.
func DemoHeadlines() []model.Headline {
	base := time.Now().UTC().Truncate(time.Minute)
	data := []struct {
		title    string
		category string
		severity int
	}{
		{"Ceasefire monitors report reduced shelling along the eastern corridor", "CONFLICT", 3},
		{"Magnitude 6.1 offshore earthquake triggers a regional tsunami watch", "DISASTER", 3},
		{"Container terminal reopens after a multi-day ransomware disruption", "CYBER", 3},
		{"Emergency services expand flood response as river levels crest", "DISASTER", 3},
		{"Parliament schedules an emergency session after coalition talks stall", "POLITICAL", 2},
		{"Medical relief convoy reaches the northern evacuation corridor", "HUMANITARIAN", 2},
		{"Airspace notice issued for a military exercise over the central sea", "CONFLICT", 3},
		{"Markets steady as energy ministers signal a supply review", "ECONOMY", 1},
		{"Coastal radar network restored after a fibre route was cut", "CYBER", 2},
		{"UN envoy opens a new round of regional talks in the capital", "POLITICAL", 2},
	}
	items := make([]model.Headline, 0, len(data))
	for index, entry := range data {
		items = append(items, model.Headline{
			Title: entry.title, Source: "DEMO WIRE", Category: entry.category,
			Summary:   "Synthetic demonstration item. Not a live report.",
			Published: base.Add(-time.Duration(index) * 7 * time.Minute),
			Severity:  entry.severity,
		})
	}
	return items
}
