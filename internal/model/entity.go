package model

import "time"

// Kind identifies the sensor family behind an entity. The TUI uses it for the
// glyph, the inspector vocabulary and the intel-wire prefix, so it deliberately
// stays finer-grained than LayerID (one layer can carry several kinds).
type Kind string

const (
	KindAircraft  Kind = "aircraft"
	KindSatellite Kind = "satellite"
	KindQuake     Kind = "earthquake"
	KindHazard    Kind = "hazard"
	KindAlert     Kind = "weather"
	KindConflict  Kind = "conflict"
	KindBase      Kind = "base"
	KindPort      Kind = "port"
	KindCamera    Kind = "camera"
	KindAirport   Kind = "airport"
	KindNoGo      Kind = "nogozone"
)

// LatLon is the only coordinate type in the codebase. Mixing (lat, lon) pairs
// across packages is how transposed coordinates happen; one type prevents it.
type LatLon struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Valid reports whether the coordinates can be plotted.
func (p LatLon) Valid() bool {
	return p.Lat >= -90 && p.Lat <= 90 && p.Lon >= -180 && p.Lon <= 180 &&
		!(p.Lat == 0 && p.Lon == 0)
}

// Entity is one track, event or static asset on the globe. The struct is the
// wire format for the cache too, so field tags are part of the on-disk schema.
type Entity struct {
	ID        string            `json:"id"`
	Layer     LayerID           `json:"layer"`
	Kind      Kind              `json:"kind"`
	Label     string            `json:"label"`
	Detail    string            `json:"detail,omitempty"`
	Lat       float64           `json:"lat"`
	Lon       float64           `json:"lon"`
	Altitude  float64           `json:"altitude,omitempty"` // metres
	Speed     float64           `json:"speed,omitempty"`    // knots
	Heading   float64           `json:"heading,omitempty"`  // degrees true
	Magnitude float64           `json:"magnitude,omitempty"`
	Severity  int               `json:"severity,omitempty"` // 1..5
	Updated   time.Time         `json:"updated,omitempty"`
	URL       string            `json:"url,omitempty"`
	Meta      map[string]string `json:"meta,omitempty"`
}

// Position returns the entity coordinate in the shared type.
func (e Entity) Position() LatLon { return LatLon{Lat: e.Lat, Lon: e.Lon} }

// SeverityRank normalises severity to 1..5 so sorting never sees zero.
func (e Entity) SeverityRank() int {
	if e.Severity < 1 {
		return 1
	}
	if e.Severity > 5 {
		return 5
	}
	return e.Severity
}

// Signal is one line on the intelligence wire. Signals are derived, not
// fetched: they are the operator-facing summary of raw entities.
type Signal struct {
	Time     time.Time `json:"time"`
	Layer    LayerID   `json:"layer"`
	EntityID string    `json:"entity_id"`
	Code     string    `json:"code"`
	Text     string    `json:"text"`
	Severity int       `json:"severity"`
}

// FeedResult is what a background fetcher sends back to the TUI event loop.
type FeedResult struct {
	Layer     LayerID       `json:"layer"`
	Entities  []Entity      `json:"entities"`
	Err       error         `json:"-"`
	FetchedAt time.Time     `json:"fetched_at"`
	Source    string        `json:"source"`
	FromCache bool          `json:"from_cache"`
	Elapsed   time.Duration `json:"elapsed"`
}
