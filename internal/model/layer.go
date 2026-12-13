package model

import "time"

// LayerID is the stable key used by flags, caches, keybindings and tests.
// Never localise it; the human label lives in LayerDef.Label.
type LayerID string

const (
	LayerAircraft   LayerID = "aircraft"
	LayerSatellites LayerID = "satellites"
	LayerSeismic    LayerID = "seismic"
	LayerHazards    LayerID = "hazards"
	LayerWeather    LayerID = "weather"
	LayerConflicts  LayerID = "conflicts"
	LayerBases      LayerID = "bases"
	LayerPorts      LayerID = "ports"
	LayerCCTV       LayerID = "cctv"
	LayerAirports   LayerID = "airports"
	LayerNoGo       LayerID = "nogozones"
)

// LayerDef is the static description of a layer. It doubles as the legend
// entry, the help row and the source attribution record.
type LayerDef struct {
	ID          LayerID
	Label       string
	Short       string
	Glyph       rune
	Color       string // hex, theme-independent sensor colour
	Description string
	Source      string
	SourceURL   string
	Live        bool
	Interval    time.Duration
	Default     bool
}

// LayerStatus is a compact HUD state. Values are shown verbatim.
type LayerStatus string

const (
	StatusStandby   LayerStatus = "STANDBY"
	StatusAcquiring LayerStatus = "ACQUIRING"
	StatusActive    LayerStatus = "ACTIVE"
	StatusCached    LayerStatus = "CACHED"
	StatusOffline   LayerStatus = "OFFLINE"
	StatusDisabled  LayerStatus = "DISABLED"
)

// LayerState is the mutable runtime view of a layer.
type LayerState struct {
	Def         LayerDef
	Enabled     bool
	Status      LayerStatus
	Entities    []Entity
	Source      string
	LastAttempt time.Time
	LastSuccess time.Time
	LastError   string
	Elapsed     time.Duration
	FromCache   bool
}

// Count is a convenience for panels that should not care whether the slice is
// a cached or live payload.
func (s LayerState) Count() int { return len(s.Entities) }

// Age returns how stale the last successful sync is. A zero time means the
// layer has never synced.
func (s LayerState) Age() time.Duration {
	if s.LastSuccess.IsZero() {
		return 0
	}
	return time.Since(s.LastSuccess)
}

// Healthy reports whether the last attempt produced data.
func (s LayerState) Healthy() bool {
	return s.Status == StatusActive || s.Status == StatusCached
}

// DefaultLayers returns the layer catalogue in display order. The order is
// intentional: live kinetic sensors first, static reference layers last, so the
// left rail reads like an ISR stack rather than an alphabetised config file.
func DefaultLayers() []LayerDef {
	return []LayerDef{
		{
			ID: LayerAircraft, Label: "AIRCRAFT", Short: "AIR", Glyph: '▲', Color: "#39c6ff",
			Description: "Live ADS-B tracks from public mirrors (adsb.lol → airplanes.live → adsb.one → OpenSky).",
			Source:      "ADS-B mirrors / OpenSky", SourceURL: "https://api.adsb.lol/v2/point/0/0/10000",
			Live: true, Interval: 15 * time.Minute, Default: true,
		},
		{
			ID: LayerSatellites, Label: "SATELLITES", Short: "SAT", Glyph: '◇', Color: "#ffb020",
			Description: "Orbital tracks propagated from CelesTrak TLEs with J2 secular perturbation.",
			Source:      "CelesTrak", SourceURL: "https://celestrak.org",
			Live: true, Interval: 30 * time.Second, Default: true,
		},
		{
			ID: LayerSeismic, Label: "SEISMIC", Short: "SEIS", Glyph: '✦', Color: "#ff4d4d",
			Description: "Earthquakes M2.5+ in the last 24h, magnitude-scaled markers.",
			Source:      "USGS", SourceURL: "https://earthquake.usgs.gov",
			Live: true, Interval: 5 * time.Minute, Default: true,
		},
		{
			ID: LayerHazards, Label: "HAZARDS", Short: "HAZ", Glyph: '◆', Color: "#ff8a3d",
			Description: "Open natural events: wildfires, storms, volcanoes, floods, drought.",
			Source:      "NASA EONET", SourceURL: "https://eonet.gsfc.nasa.gov",
			Live: true, Interval: 10 * time.Minute, Default: true,
		},
		{
			ID: LayerWeather, Label: "WX ALERTS", Short: "WX", Glyph: '≈', Color: "#7dd3fc",
			Description: "Active NWS watches, warnings and advisories with polygon centroids.",
			Source:      "NOAA / NWS", SourceURL: "https://api.weather.gov",
			Live: true, Interval: 10 * time.Minute, Default: false,
		},
		{
			ID: LayerConflicts, Label: "CONFLICT", Short: "CNF", Glyph: '✕', Color: "#ff4d6d",
			Description: "Curated open-source conflict and unrest flashpoints with intensity grades.",
			Source:      "Curated OSINT (embedded)", SourceURL: "https://www.wikidata.org",
			Live: false, Interval: 0, Default: true,
		},
		{
			ID: LayerBases, Label: "MIL BASES", Short: "BASE", Glyph: '⌂', Color: "#c9a227",
			Description: "Curated military installations and strategic facilities (approximate coordinates).",
			Source:      "Curated OSINT (embedded)", SourceURL: "",
			Live: false, Interval: 0, Default: true,
		},
		{
			ID: LayerPorts, Label: "PORTS", Short: "PORT", Glyph: '⊔', Color: "#00ffd5",
			Description: "World Port Index subset with harbour size classification.",
			Source:      "NGA World Port Index", SourceURL: "https://msi.nga.mil/Publications/WPI",
			Live: false, Interval: 0, Default: false,
		},
		{
			ID: LayerCCTV, Label: "CCTV", Short: "CAM", Glyph: '◉', Color: "#b6f09c",
			Description: "Curated live public cameras; press O to open a feed in the browser.",
			Source:      "Public camera networks", SourceURL: "",
			Live: false, Interval: 0, Default: false,
		},
		{
			ID: LayerAirports, Label: "AIRPORTS", Short: "AP", Glyph: '+', Color: "#93c5fd",
			Description: "Large airports with scheduled service and an IATA code.",
			Source:      "OurAirports", SourceURL: "https://ourairports.com/data/",
			Live: false, Interval: 0, Default: false,
		},
		{
			ID: LayerNoGo, Label: "NO-GO ZONES", Short: "NGO", Glyph: '⊘', Color: "#a78bfa",
			Description: "Restricted, exclusion and disaster zones with a display radius.",
			Source:      "Curated OSINT (embedded)", SourceURL: "",
			Live: false, Interval: 0, Default: false,
		},
	}
}

// LayerByID resolves a layer definition by its stable key.
func LayerByID(id LayerID) (LayerDef, bool) {
	for _, def := range DefaultLayers() {
		if def.ID == id {
			return def, true
		}
	}
	return LayerDef{}, false
}

// View is the globe camera. Lon/Lat are the sub-camera point, Zoom is the
// orthographic radius multiplier (1 = hemisphere, 3 = regional close-up).
type View struct {
	Lat        float64
	Lon        float64
	Zoom       float64
	AutoRotate bool
}

// DefaultView opens over the Middle East / East Africa corridor: the densest
// live-signal theatre at any given hour. Zoom 0.95 leaves a one-cell margin for
// the atmosphere ring so the globe reads as a sphere, not as a filled panel.
func DefaultView() View {
	return View{Lat: 0, Lon: 20, Zoom: 0.95, AutoRotate: false}
}

// DisplayMode is the visual shader of the globe. It maps to a Theme in the TUI.
type DisplayMode string

const (
	ModeDefault DisplayMode = "DEFAULT"
	ModeNVG     DisplayMode = "NVG"
	ModeFLIR    DisplayMode = "FLIR"
	ModeCRT     DisplayMode = "CRT"
	ModeGOD     DisplayMode = "GOD"
	ModeSurv    DisplayMode = "SURV"
)

// DisplayModes is the cycle order used by the V key.
var DisplayModes = []DisplayMode{ModeDefault, ModeNVG, ModeFLIR, ModeCRT, ModeGOD, ModeSurv}

// ConsoleOptions is the parsed configuration shared by `globe`, `demo` and the
// one-shot renderer. Keeping it in model avoids a functions↔tui import cycle.
type ConsoleOptions struct {
	View        View
	Mode        DisplayMode
	Layers      []LayerID
	Offline     bool
	Demo        bool
	NoBoot      bool
	NoColor     bool
	Once        bool
	Width       int
	Height      int
	SVGPath     string
	SnapshotDir string
	Refresh     time.Duration
	Duration    time.Duration
	Bell        bool
	Seed        int64
}
