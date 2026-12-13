package feeds

import (
	"strings"
	"testing"

	"github.com/ctkqiang/qianliyan/internal/model"
)

const rssFixture = `<?xml version="1.0"?>
<rss version="2.0"><channel>
<title>Test</title>
<item>
  <title>Earthquake strikes &amp; coastal towns brace for tsunami</title>
  <link>https://example.test/story</link>
  <pubDate>Sun, 13 Dec 2026 12:00:00 +0000</pubDate>
  <description>&lt;p&gt;A &lt;b&gt;summary&lt;/b&gt; with markup.&lt;/p&gt;</description>
</item>
</channel></rss>`

const rdfFixture = `<?xml version="1.0"?>
<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"
         xmlns="http://purl.org/rss/1.0/"
         xmlns:dc="http://purl.org/dc/elements/1.1/">
  <item>
    <title>Ransomware disrupts a container terminal</title>
    <link>https://example.test/cyber</link>
    <dc:date>2026-12-13T11:30:00Z</dc:date>
  </item>
</rdf:RDF>`

const atomFixture = `<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>Ceasefire talks resume</title>
    <link href="https://example.test/peace" />
    <updated>2026-12-13T10:00:00Z</updated>
    <summary>Delegations meet in the capital.</summary>
  </entry>
</feed>`

func TestParseRSS(t *testing.T) {
	items := parseNewsFeed([]byte(rssFixture), "Test Wire")
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	item := items[0]
	if item.Title != "Earthquake strikes & coastal towns brace for tsunami" {
		t.Fatalf("title = %q", item.Title)
	}
	if item.URL != "https://example.test/story" {
		t.Fatalf("url = %q", item.URL)
	}
	if !strings.Contains(item.Summary, "summary") || strings.Contains(item.Summary, "<b>") {
		t.Fatalf("summary = %q", item.Summary)
	}
	if item.Category != "DISASTER" || item.Severity != 3 {
		t.Fatalf("classification = %s/%d", item.Category, item.Severity)
	}
	if item.Published.UTC().Format("15:04") != "12:00" {
		t.Fatalf("published = %s", item.Published)
	}
}

func TestParseRDFDate(t *testing.T) {
	items := parseNewsFeed([]byte(rdfFixture), "DW World")
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	if items[0].Category != "CYBER" {
		t.Fatalf("category = %s", items[0].Category)
	}
	if items[0].Published.IsZero() {
		t.Fatal("dc:date was not parsed")
	}
}

func TestParseAtom(t *testing.T) {
	items := parseNewsFeed([]byte(atomFixture), "UN News")
	if len(items) != 1 {
		t.Fatalf("items = %d", len(items))
	}
	if items[0].URL != "https://example.test/peace" {
		t.Fatalf("url = %q", items[0].URL)
	}
	if items[0].Category != "CONFLICT" {
		t.Fatalf("category = %s", items[0].Category)
	}
}

func TestCleanNewsText(t *testing.T) {
	got := cleanNewsText("  <p>Hello &amp; <b>World</b>\x1b[31m red</p>  ")
	if got != "Hello & World red" {
		t.Fatalf("cleanNewsText = %q", got)
	}
}

func TestClassifyHeadlines(t *testing.T) {
	cases := map[string]string{
		"Missile strikes hit the port":              "CONFLICT",
		"Wildfire forces evacuations":               "DISASTER",
		"Ransomware breach at a logistics operator": "CYBER",
		"Parliament calls a snap election":          "POLITICAL",
		"Markets rally as tariffs are paused":       "ECONOMY",
		"Local bakery wins a design award":          "WORLD",
	}
	for input, want := range cases {
		got, _ := classifyHeadline(input, "", "Test")
		if got != want {
			t.Fatalf("classify(%q) = %s, want %s", input, got, want)
		}
	}
	if got, _ := classifyHeadline("Aid convoy arrives", "", "ReliefWeb"); got != "HUMANITARIAN" {
		t.Fatalf("ReliefWeb category = %s", got)
	}
}

func TestSelectDiverseHeadlines(t *testing.T) {
	items := []model.Headline{
		{Title: "A1", Source: "A"}, {Title: "A2", Source: "A"}, {Title: "A3", Source: "A"},
		{Title: "B1", Source: "B"}, {Title: "C1", Source: "C"}, {Title: "D1", Source: "D"},
		{Title: "E1", Source: "E"}, {Title: "F1", Source: "F"},
	}
	selected := SelectHeadlines(items, 6, 6)
	if len(selected) != 6 {
		t.Fatalf("selected = %d", len(selected))
	}
	seen := map[string]bool{}
	for _, item := range selected {
		if seen[item.Source] {
			t.Fatalf("source %s duplicated at limit 6", item.Source)
		}
		seen[item.Source] = true
	}
	if len(SelectHeadlines(items, 20, 6)) != len(items) {
		t.Fatal("selection dropped items below the limit")
	}
}

func TestDemoHeadlines(t *testing.T) {
	items := DemoHeadlines()
	if len(items) < 5 {
		t.Fatalf("demo headlines = %d", len(items))
	}
	for _, item := range items {
		if item.Source != "DEMO WIRE" || item.Title == "" || item.Category == "" {
			t.Fatalf("bad demo headline: %+v", item)
		}
	}
}
