package model

import "time"

// Headline is one item on the world news wire. Headlines are deliberately a
// text stream rather than a globe layer: an article's dateline is not a precise
// coordinate, and inventing one would be worse than showing none.
type Headline struct {
	Title     string    `json:"title"`
	Source    string    `json:"source"`
	URL       string    `json:"url,omitempty"`
	Category  string    `json:"category"`
	Summary   string    `json:"summary,omitempty"`
	Published time.Time `json:"published"`
	Severity  int       `json:"severity"`
}

// HeadlineResult is what the background news fetch returns to the TUI and CLI.
type HeadlineResult struct {
	Items     []Headline
	Err       error
	FromCache bool
	FetchedAt time.Time
	Sources   int
}
