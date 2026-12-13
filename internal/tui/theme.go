package tui

import (
	"fmt"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// Theme is the visual shader applied to the globe and the HUD. The six modes
// cover Normal, NVG, FLIR, CRT, God and Surveillance.
//
// Every colour is a hex string so truecolor terminals get the intended palette
// and the SVG snapshot gets exactly the same values.
type Theme struct {
	Name      model.DisplayMode
	Label     string
	Tagline   string
	BG        string
	Panel     string
	PanelAlt  string
	Border    string
	BorderDim string
	Text      string
	Dim       string
	Accent    string
	Accent2   string
	Good      string
	Warn      string
	Bad       string
	Info      string

	GlobeOcean     string
	GlobeOceanDeep string
	GlobeLandLow   string
	GlobeLandMid   string
	GlobeLandHigh  string
	GlobeGrid      string
	GlobeRim       string
	GlobeNight     string
	Space          string
	Scanline       string
	Sensor         string

	Scan  bool
	Noise bool
}

var themes = map[model.DisplayMode]Theme{
	model.ModeDefault: {
		Name: model.ModeDefault, Label: "COMBAT", Tagline: "TACTICAL TEAL",
		BG: "#02070a", Panel: "#051016", PanelAlt: "#071a21",
		Border: "#1c4a52", BorderDim: "#123239",
		Text: "#c8f4ef", Dim: "#5b7d80", Accent: "#35e0d0", Accent2: "#7cf7c8",
		Good: "#48f08b", Warn: "#ffc857", Bad: "#ff5a5f", Info: "#64b5f6",
		GlobeOcean: "#061e26", GlobeOceanDeep: "#020f14", GlobeLandLow: "#0e352b",
		GlobeLandMid: "#2f7a63", GlobeLandHigh: "#8ff2d4", GlobeGrid: "#0c2a31",
		GlobeRim: "#35e0d0", GlobeNight: "#04181c", Space: "#02070a",
		Scanline: "#0a2227", Sensor: "#d8fffa",
	},
	model.ModeNVG: {
		Name: model.ModeNVG, Label: "NVG", Tagline: "NIGHT VISION GOGGLES",
		BG: "#010602", Panel: "#021008", PanelAlt: "#03180b",
		Border: "#1f5b28", BorderDim: "#143c1c",
		Text: "#a9ffb8", Dim: "#4f8a58", Accent: "#00ff41", Accent2: "#7dff9a",
		Good: "#00ff41", Warn: "#ffd23f", Bad: "#ff5c5c", Info: "#6dff8a",
		GlobeOcean: "#05230d", GlobeOceanDeep: "#020f06", GlobeLandLow: "#0a3d13",
		GlobeLandMid: "#1c8b2e", GlobeLandHigh: "#7dff8f", GlobeGrid: "#0b2a10",
		GlobeRim: "#00ff41", GlobeNight: "#03140a", Space: "#010602",
		Scanline: "#06200b", Sensor: "#afffbf",
		Scan: true, Noise: true,
	},
	model.ModeFLIR: {
		Name: model.ModeFLIR, Label: "FLIR", Tagline: "FORWARD LOOKING INFRARED",
		BG: "#050505", Panel: "#0d0d0d", PanelAlt: "#141414",
		Border: "#3a3a3a", BorderDim: "#232323",
		Text: "#ededed", Dim: "#8a8a8a", Accent: "#ff7a1a", Accent2: "#ffd0a3",
		Good: "#f2f2f2", Warn: "#ffb347", Bad: "#ff3b30", Info: "#bdbdbd",
		GlobeOcean: "#171717", GlobeOceanDeep: "#0a0a0a", GlobeLandLow: "#4a4a4a",
		GlobeLandMid: "#a8a8a8", GlobeLandHigh: "#ffffff", GlobeGrid: "#262626",
		GlobeRim: "#ff7a1a", GlobeNight: "#0a0a0a", Space: "#050505",
		Scanline: "#1a1a1a", Sensor: "#ffffff",
	},
	model.ModeCRT: {
		Name: model.ModeCRT, Label: "CRT", Tagline: "PHOSPHOR TERMINAL",
		BG: "#0b0700", Panel: "#140e00", PanelAlt: "#1c1400",
		Border: "#5a3d00", BorderDim: "#332400",
		Text: "#ffe2a8", Dim: "#8a6a20", Accent: "#ffaa00", Accent2: "#ffd166",
		Good: "#ffcc66", Warn: "#ffb000", Bad: "#ff5a00", Info: "#ffcc66",
		GlobeOcean: "#241800", GlobeOceanDeep: "#120c00", GlobeLandLow: "#4a3400",
		GlobeLandMid: "#a87800", GlobeLandHigh: "#ffe08a", GlobeGrid: "#332400",
		GlobeRim: "#ffaa00", GlobeNight: "#120c00", Space: "#0b0700",
		Scanline: "#241900", Sensor: "#ffdd99",
		Scan: true, Noise: true,
	},
	model.ModeGOD: {
		Name: model.ModeGOD, Label: "GOD", Tagline: "ALL-SEEING OVERDRIVE",
		BG: "#05000a", Panel: "#0b0014", PanelAlt: "#120021",
		Border: "#5a1a7a", BorderDim: "#350d4a",
		Text: "#e6f8ff", Dim: "#8f7bb0", Accent: "#ff00ff", Accent2: "#00ffff",
		Good: "#00ff9f", Warn: "#ffd400", Bad: "#ff0055", Info: "#00e5ff",
		GlobeOcean: "#120021", GlobeOceanDeep: "#08000f", GlobeLandLow: "#3a0060",
		GlobeLandMid: "#9b30ff", GlobeLandHigh: "#00ffff", GlobeGrid: "#2a0040",
		GlobeRim: "#ff00ff", GlobeNight: "#120021", Space: "#05000a",
		Scanline: "#1a0030", Sensor: "#ffffff",
	},
	model.ModeSurv: {
		Name: model.ModeSurv, Label: "SURV", Tagline: "SURVEILLANCE BLUE",
		BG: "#020814", Panel: "#04101f", PanelAlt: "#06182b",
		Border: "#1e3a5f", BorderDim: "#122640",
		Text: "#dbeafe", Dim: "#6b8db5", Accent: "#7dd3fc", Accent2: "#bae6fd",
		Good: "#38f0c0", Warn: "#fbbf24", Bad: "#fb7185", Info: "#93c5fd",
		GlobeOcean: "#082036", GlobeOceanDeep: "#030d18", GlobeLandLow: "#123a5a",
		GlobeLandMid: "#2b7aa6", GlobeLandHigh: "#9be3ff", GlobeGrid: "#0b2033",
		GlobeRim: "#7dd3fc", GlobeNight: "#051426", Space: "#020814",
		Scanline: "#0a1d30", Sensor: "#dff4ff",
	},
}

// ThemeFor resolves a mode, defaulting to COMBAT rather than an empty theme.
func ThemeFor(mode model.DisplayMode) Theme {
	if theme, ok := themes[mode]; ok {
		return theme
	}
	return themes[model.ModeDefault]
}

// NextMode cycles the shader order used by the V key.
func NextMode(current model.DisplayMode) model.DisplayMode {
	for index, mode := range model.DisplayModes {
		if mode == current {
			return model.DisplayModes[(index+1)%len(model.DisplayModes)]
		}
	}
	return model.ModeDefault
}

// SeverityColor maps 1..5 to the theme's semantic ramp.
func (t Theme) SeverityColor(severity int) string {
	switch {
	case severity >= 5:
		return t.Bad
	case severity >= 4:
		return t.Warn
	case severity >= 3:
		return t.Accent2
	default:
		return t.Dim
	}
}

// SensorColor tints a layer's sensor colour for the active shader. NVG/FLIR/CRT
// are monochrome by nature, so sensor identity is carried by the glyph and the
// rail rather than by hue.
func (t Theme) SensorColor(sensorHex string, severity int) string {
	switch t.Name {
	case model.ModeNVG:
		if severity >= 4 {
			return t.Warn
		}
		return t.Accent
	case model.ModeFLIR:
		if severity >= 4 {
			return t.Bad
		}
		return t.Sensor
	case model.ModeCRT:
		if severity >= 4 {
			return t.Bad
		}
		return t.Accent
	case model.ModeSurv:
		return t.Accent
	default:
		if sensorHex != "" {
			return sensorHex
		}
		return t.Sensor
	}
}

// Shade multiplies a hex colour by factor (0..1) for terminator shading.
func Shade(hex string, factor float64) string {
	r, g, b, ok := parseHex(hex)
	if !ok {
		return hex
	}
	factor = clampFloat(factor, 0, 1)
	return fmt.Sprintf("#%02x%02x%02x", int(float64(r)*factor), int(float64(g)*factor), int(float64(b)*factor))
}

// Blend linearly interpolates two hex colours. t=0 returns a, t=1 returns b.
func Blend(a, b string, t float64) string {
	ar, ag, ab, okA := parseHex(a)
	br, bg, bb, okB := parseHex(b)
	if !okA || !okB {
		return a
	}
	t = clampFloat(t, 0, 1)
	lerp := func(x, y int) int { return int(float64(x) + (float64(y)-float64(x))*t) }
	return fmt.Sprintf("#%02x%02x%02x", lerp(ar, br), lerp(ag, bg), lerp(ab, bb))
}

func parseHex(hex string) (int, int, int, bool) {
	value := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(value) != 6 {
		return 0, 0, 0, false
	}
	var r, g, b int
	if _, err := fmt.Sscanf(value, "%02x%02x%02x", &r, &g, &b); err != nil {
		return 0, 0, 0, false
	}
	return r, g, b, true
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// Styles used across panels. Keeping constructors here prevents every panel
// from re-deriving the same combinations.
func (t Theme) BaseStyle() Style { return Style{Fg: t.Text, Bg: t.BG} }
func (t Theme) DimStyle() Style  { return Style{Fg: t.Dim, Bg: t.BG} }
func (t Theme) PanelStyle() Style {
	return Style{Fg: t.Text, Bg: t.Panel}
}
func (t Theme) BorderStyle() Style {
	return Style{Fg: t.Border, Bg: t.Panel}
}
func (t Theme) AccentStyle() Style {
	return Style{Fg: t.Accent, Bg: t.Panel, Bold: true}
}
