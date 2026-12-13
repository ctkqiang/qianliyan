package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Focus identifies which pane owns the arrow keys.
type Focus int

const (
	FocusGlobe Focus = iota
	FocusLayers
	FocusWire
)

func (f Focus) String() string {
	switch f {
	case FocusLayers:
		return "SENSORS"
	case FocusWire:
		return "WIRE"
	default:
		return "GLOBE"
	}
}

// FrameState is the complete input to one rendered frame. Keeping it a plain
// struct (no methods into the live App) makes `globe --once` and the golden
// tests use exactly the same renderer as the interactive console.
type FrameState struct {
	Opts model.ConsoleOptions

	Layers   []model.LayerState
	View     model.View
	Mode     model.DisplayMode
	Selected *model.Entity
	Wire     []model.Signal

	Focus         Focus
	SelectedLayer int
	SelectedWire  int

	Now      time.Time
	Started  time.Time
	Frame    int
	FPS      int
	InFlight map[model.LayerID]bool

	Toast         string
	ToastLevel    string
	Help          bool
	PaletteActive bool
	PaletteInput  string
	Boot          bool
	BootElapsed   time.Duration

	Offline bool
	Demo    bool
	Paused  bool
	LogPath string

	Headlines    []model.Headline
	NewsIndex    int
	NewsOverlay  bool
	NewsCursor   int
	NewsInFlight bool
	NewsError    string
	NewsUpdated  time.Time
	NewsSources  int
}

// RenderFrame composes the whole screen. It is pure: no globals, no clock reads
// (state.Now is authoritative), no I/O. That is what lets snapshots be tested.
func RenderFrame(state FrameState, width, height int) *Canvas {
	if width < 10 || height < 6 {
		width, height = 10, 6
	}
	if state.Now.IsZero() {
		state.Now = time.Now().UTC()
	}
	if state.Started.IsZero() {
		state.Started = state.Now
	}
	if state.InFlight == nil {
		state.InFlight = map[model.LayerID]bool{}
	}

	theme := ThemeFor(state.Mode)
	canvas := NewCanvas(width, height)
	canvas.Fill(canvas.Bounds(), Style{Bg: theme.BG})

	if state.Boot {
		drawBoot(canvas, theme, state)
		return canvas
	}

	layout := ComputeLayout(width, height)
	drawOuterFrame(canvas, theme)
	drawHeader(canvas, layout, state, theme)
	if layout.ShowLeft {
		drawLayerRail(canvas, layout.Left, state, theme)
	}
	if layout.ShowRight {
		drawInspector(canvas, layout.Right, state, theme)
	}
	drawGlobePanel(canvas, layout.Globe, state, theme)
	drawFooter(canvas, layout, state, theme)

	if state.Help {
		drawHelp(canvas, state, theme)
	}
	if !layout.ShowRight && state.Focus == FocusWire && !state.Help && !state.PaletteActive {
		drawWireOverlay(canvas, layout, state, theme)
	}
	if state.NewsOverlay && !state.Help && !state.PaletteActive {
		drawNewsOverlay(canvas, state, theme)
	}
	if state.PaletteActive {
		drawPalette(canvas, layout, state, theme)
	}
	if state.Toast != "" && !state.PaletteActive {
		drawToast(canvas, layout, state, theme)
	}
	return canvas
}

func drawOuterFrame(canvas *Canvas, theme Theme) {
	style := Style{Fg: theme.Border, Bg: theme.BG}
	canvas.Box(canvas.Bounds(), style, "")
	if canvas.Width() >= 62 {
		title := "┤ QIANLIYAN // 千里眼 ├"
		canvas.Center(0, 0, canvas.Width(), title, Style{Fg: theme.Dim, Bg: theme.BG})
	}
}

func drawHeader(canvas *Canvas, layout Layout, state FrameState, theme Theme) {
	y := layout.Header.Y
	width := layout.Header.W
	if width < 20 {
		return
	}

	// Very narrow terminals get a compact stamp: wordmark plus provenance, no
	// clock, no link counters. The DEMO/OFFLINE badge must survive every size.
	if width < 64 {
		x := layout.Header.X + 1
		if state.Demo || state.Offline || state.Paused {
			badge := " DEMO "
			switch {
			case state.Demo:
				badge = " DEMO "
			case state.Offline:
				badge = " OFF "
			case state.Paused:
				badge = " PAUSE "
			}
			canvas.Fill(Rect{X: x, Y: y, W: utilities.Width(badge), H: 1}, Style{Bg: theme.Warn})
			x = canvas.Text(x, y, badge, Style{Fg: theme.BG, Bg: theme.Warn, Bold: true}) + 1
		}
		canvas.Text(x, y, "QIANLIYAN", Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
		return
	}

	// Left: wordmark. On narrow terminals the DEMO badge lives here because the
	// second header row is unavailable.
	x := layout.Header.X + 1
	if width >= 40 {
		badge := ""
		badgeStyle := Style{Fg: theme.BG, Bg: theme.Warn, Bold: true}
		switch {
		case state.Demo:
			badge = " DEMO "
		case state.Offline:
			badge = " OFFLINE "
		case state.Paused:
			badge = " PAUSED "
		}
		if badge != "" {
			canvas.Fill(Rect{X: x, Y: y, W: utilities.Width(badge), H: 1}, Style{Bg: badgeStyle.Bg})
			x = canvas.Text(x, y, badge, badgeStyle) + 1
		}
	}
	brand := "QIANLIYAN"
	x = canvas.Text(x, y, brand, Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
	x = canvas.Text(x, y, " // 千里眼", Style{Fg: theme.Dim, Bg: theme.BG})
	x = canvas.Text(x, y, " "+constants.VersionLabel(), Style{Fg: theme.Border, Bg: theme.BG, Dim: true})
	brandEnd := x

	// Right: shader badge + DEFCON + link.
	mode := theme.Label
	defcon, defconLabel := defconFor(state.Layers)
	linkActive, linkTotal := linkCounts(state.Layers)

	right := fmt.Sprintf("DEFCON %s  LINK %d/%d", defconLabel, linkActive, linkTotal)
	rightWidth := utilities.Width(right)
	rightX := layout.Header.X + width - rightWidth - 1

	if rightX > brandEnd+2 {
		canvas.Text(rightX, y, right, Style{Fg: theme.Dim, Bg: theme.BG})
		canvas.Text(rightX, y, "DEFCON "+defconLabel, Style{Fg: theme.SeverityColor(6 - defcon), Bg: theme.BG, Bold: true})
		// Badge.
		badge := " " + mode + " "
		badgeX := rightX - utilities.Width(badge) - 2
		if badgeX > brandEnd+2 {
			canvas.Fill(Rect{X: badgeX, Y: y, W: utilities.Width(badge), H: 1}, Style{Bg: theme.Accent})
			canvas.Text(badgeX, y, badge, Style{Fg: theme.BG, Bg: theme.Accent, Bold: true})
		}
	}

	// Centre: UTC clock, only if it fits between brand and right block.
	clock := state.Now.UTC().Format("2006-01-02 15:04:05Z")
	clockWidth := utilities.Width(clock)
	clockX := layout.Header.X + (width-clockWidth)/2
	if clockX > brandEnd+2 && clockX+clockWidth < rightX-2 {
		canvas.Text(clockX, y, clock, Style{Fg: theme.Text, Bg: theme.BG})
	}

	if layout.Header.H < 2 {
		return
	}

	// Second row: subtitle + mode flags on the left, mission counters centred,
	// AO on the right. Each segment is measured before drawing so a narrow
	// terminal drops the centre instead of overprinting the flags.
	row := y + 1
	subtitle := "ISR CONSOLE · GLOBAL SENSOR FUSION"
	leftEnd := canvas.Text(layout.Header.X+1, row, subtitle, Style{Fg: theme.Border, Bg: theme.BG})

	flagStyle := Style{Fg: theme.Warn, Bg: theme.BG, Bold: true}
	if state.Offline && !state.Demo {
		leftEnd = canvas.Text(leftEnd+2, row, "OFFLINE", flagStyle)
	}
	if state.Paused {
		leftEnd = canvas.Text(leftEnd+2, row, "PAUSED", flagStyle)
	}

	ao := fmt.Sprintf("AO %.1f/%.1f  Z%.2f", state.View.Lat, state.View.Lon, state.View.Zoom)
	aoWidth := utilities.Width(ao)
	aoX := layout.Header.X + width - aoWidth - 1
	canvas.Text(aoX, row, ao, Style{Fg: theme.Dim, Bg: theme.BG})

	elapsed := state.Now.Sub(state.Started)
	if elapsed < 0 {
		elapsed = 0
	}
	mission := fmt.Sprintf("T+%s  FRM %05d  FPS %02d", formatMission(elapsed), state.Frame%100000, state.FPS)
	missionWidth := utilities.Width(mission)
	missionX := layout.Header.X + (width-missionWidth)/2
	if missionX > leftEnd+3 && missionX+missionWidth < aoX-3 {
		canvas.Text(missionX, row, mission, Style{Fg: theme.Dim, Bg: theme.BG})
	}
}

func drawGlobePanel(canvas *Canvas, rect Rect, state FrameState, theme Theme) {
	if rect.Empty() {
		return
	}
	panel := canvas.Sub(rect.X, rect.Y, rect.W, rect.H)
	title := fmt.Sprintf("GLOBE // %s // Z%.2f", geo.FormatLatLonCompact(model.LatLon{Lat: state.View.Lat, Lon: state.View.Lon}), state.View.Zoom)
	panel.Box(panel.Bounds(), Style{Fg: theme.Border, Bg: theme.BG}, title)

	innerW := rect.W - 2
	innerH := rect.H - 2
	if innerW < 4 || innerH < 3 {
		return
	}
	inner := panel.Sub(1, 1, innerW, innerH)
	// Provenance is already stamped in the header and ticker; repeating it in
	// the globe HUD made the picture busier without adding information.
	hits := DrawGlobeWithFlag(inner, state.View, theme, state.Layers, state.Selected, state.Frame, "")

	tracks := 0
	enabled := 0
	for _, layer := range state.Layers {
		if layer.Enabled {
			enabled++
			tracks += layer.Count()
		}
	}
	if innerW > 46 {
		hud := Style{Fg: theme.Dim, Bg: theme.Space}
		inner.Fill(Rect{X: 0, Y: innerH - 1, W: innerW, H: 1}, Style{Bg: theme.Space})
		inner.Text(1, innerH-1, fmt.Sprintf("SENSORS %d/%d · PLOT %s/%s", enabled, len(state.Layers), utilities.HumanInt(len(hits)), utilities.HumanInt(tracks)), hud)
		inner.TextRight(1, innerH-1, innerW-2, "GRID 30°", hud)
	}

	if enabled == 0 {
		message := "ALL SENSORS STANDBY · PRESS 1-9 OR L"
		inner.Center(0, innerH/2, innerW, message, Style{Fg: theme.Warn, Bg: theme.Space, Bold: true})
	}
}

func drawFooter(canvas *Canvas, layout Layout, state FrameState, theme Theme) {
	if layout.Footer.Empty() {
		return
	}
	keysRow := layout.Ticker
	if layout.ShowKeys {
		keysRow = layout.FooterKeys
	}

	hints := footerHints(state)
	if state.PaletteActive {
		hints = []hint{{"ENTER", "EXEC"}, {"ESC", "CANCEL"}, {"TAB", "COMPLETE"}}
	}
	drawHints(canvas, keysRow, hints, theme)

	// Ticker background.
	ticker := layout.Ticker
	canvas.Fill(Rect{X: ticker.X, Y: ticker.Y, W: ticker.W, H: 1}, Style{Bg: theme.PanelAlt})
	canvas.Text(ticker.X, ticker.Y, " ", Style{Bg: theme.PanelAlt})

	recX := ticker.X + 1
	statusLabel := "LIVE"
	statusColor := theme.Good
	switch {
	case state.Demo:
		statusLabel, statusColor = "DEMO", theme.Warn
	case state.Offline:
		statusLabel, statusColor = "CACHE", theme.Warn
	case state.Paused:
		statusLabel, statusColor = "PAUSE", theme.Dim
	}
	recStyle := Style{Fg: statusColor, Bg: theme.PanelAlt, Bold: true}
	if state.Frame/5%2 == 0 {
		canvas.Text(recX, ticker.Y, "●", recStyle)
	} else {
		canvas.Text(recX, ticker.Y, "○", recStyle)
	}
	recX = canvas.Text(recX+1, ticker.Y, " "+statusLabel, Style{Fg: statusColor, Bg: theme.PanelAlt})
	recX = canvas.Text(recX+1, ticker.Y, state.Now.UTC().Format("15:04:05Z"), Style{Fg: theme.Text, Bg: theme.PanelAlt})

	// Latest signal, right after the session clock.
	textX := recX + 2
	right := fmt.Sprintf("AO %s  %s", geo.FormatLatLon(model.LatLon{Lat: state.View.Lat, Lon: state.View.Lon}), geo.GridRef(model.LatLon{Lat: state.View.Lat, Lon: state.View.Lon}))
	rightWidth := utilities.Width(right)
	rightX := ticker.X + ticker.W - rightWidth - 1

	if textX < rightX-8 {
		latest := "ALL SENSORS NOMINAL · NO ACTIVE SIGNALS"
		style := Style{Fg: theme.Dim, Bg: theme.PanelAlt}
		if len(state.Wire) > 0 {
			signal := state.Wire[0]
			latest = fmt.Sprintf("%s  %s  %s", signal.Time.UTC().Format("15:04Z"), signal.Code, signal.Text)
			style.Fg = theme.SeverityColor(signal.Severity)
		}
		canvas.Text(textX, ticker.Y, utilities.Truncate(latest, rightX-textX-2), style)
	}
	if rightX > ticker.X+10 {
		canvas.Text(rightX, ticker.Y, right, Style{Fg: theme.Dim, Bg: theme.PanelAlt})
	}

	if layout.ShowNews {
		drawNewsTicker(canvas, layout.NewsTicker, state, theme)
	}
}

type hint struct {
	key   string
	label string
}

func footerHints(state FrameState) []hint {
	if state.Help {
		return []hint{{"F1/?", "CLOSE MANUAL"}}
	}
	switch state.Focus {
	case FocusLayers:
		return []hint{
			{"↑↓", "SELECT"}, {"SPACE", "TOGGLE"}, {"ENTER", "LOCK"},
			{"R", "SYNC"}, {"ESC", "GLOBE"}, {"Q", "QUIT"},
		}
	case FocusWire:
		return []hint{
			{"↑↓", "SIGNAL"}, {"ENTER", "LOCK"}, {"C", "CENTRE"},
			{"ESC", "GLOBE"}, {"Q", "QUIT"},
		}
	default:
		return []hint{
			{"←↑↓→", "SLEW"}, {"+/-", "ZOOM"}, {"SPACE", "AUTO"},
			{"V", "MODE"}, {"T", "TGT"}, {"R", "SYNC"},
			{"N", "NEWS"}, {"?", "HELP"}, {"Q", "QUIT"},
		}
	}
}

func drawHints(canvas *Canvas, rect Rect, hints []hint, theme Theme) {
	if rect.Empty() {
		return
	}
	x := rect.X
	limit := rect.X + rect.W
	for index, item := range hints {
		if index > 0 {
			if x+1 >= limit {
				break
			}
			canvas.Text(x, rect.Y, " ", Style{Bg: theme.BG})
			x++
		}
		key := "[" + item.key + "]"
		label := " " + item.label
		width := utilities.Width(key + label)
		if x+width > limit {
			break
		}
		x = canvas.Text(x, rect.Y, key, Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
		x = canvas.Text(x, rect.Y, label, Style{Fg: theme.Dim, Bg: theme.BG})
	}
}

func drawPalette(canvas *Canvas, layout Layout, state FrameState, theme Theme) {
	width := minInt(84, canvas.Width()-8)
	if width < 30 {
		width = canvas.Width() - 2
	}
	height := 3
	x := (canvas.Width() - width) / 2
	y := canvas.Height() - layout.Footer.H - height - 1
	if y < 2 {
		y = 2
	}
	panel := canvas.Sub(x, y, width, height)
	panel.Fill(panel.Bounds(), Style{Bg: theme.PanelAlt})
	panel.Box(panel.Bounds(), Style{Fg: theme.Accent, Bg: theme.PanelAlt}, "COMMAND")

	prompt := ":"
	input := state.PaletteInput
	footer := "ENTER EXEC · ESC CANCEL · TAB COMPLETE"
	if width > 60 {
		panel.TextRight(2, 1, width-4, footer, Style{Fg: theme.Dim, Bg: theme.PanelAlt})
	}
	xPos := panel.Text(2, 1, prompt+" ", Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
	available := width - 4 - utilities.Width(footer) - 2
	if available < 10 {
		available = width - 6
	}
	visibleInput := input
	if utilities.Width(visibleInput) > available {
		visibleInput = visibleInput[utilities.Width(visibleInput)-available:]
	}
	xPos = panel.Text(xPos, 1, visibleInput, Style{Fg: theme.Space, Bg: theme.PanelAlt})
	// Cursor.
	cursor := "█"
	if state.Frame/4%2 == 0 {
		cursor = "_"
	}
	panel.Text(xPos, 1, cursor, Style{Fg: theme.Accent, Bg: theme.PanelAlt, Blink: true})

	// Inline completion hint.
	suggestion := paletteSuggestion(input)
	if suggestion != "" && xPos+2+utilities.Width(suggestion) < width-2 {
		panel.Text(xPos+2, 1, suggestion, Style{Fg: theme.Border, Bg: theme.PanelAlt})
	}
}

func paletteSuggestion(input string) string {
	fields := strings.Fields(strings.ToLower(input))
	if len(fields) == 0 {
		return "goto <lat> <lon> · layer <id> on|off · mode <nvg|flir|crt|god|surv|combat> · target <query>"
	}
	switch fields[0] {
	case "goto":
		if len(fields) < 3 {
			return "<lat> <lon>   e.g. goto 51.5 -0.12"
		}
	case "layer":
		if len(fields) < 3 {
			return "<aircraft|satellites|seismic|hazards|weather|conflicts|bases|ports|cctv|airports|nogozones> on|off"
		}
	case "mode", "theme":
		if len(fields) < 2 {
			return "combat | nvg | flir | crt | god | surv"
		}
	case "target":
		return "callsign, place or id fragment"
	}
	return ""
}

func drawToast(canvas *Canvas, layout Layout, state FrameState, theme Theme) {
	width := minInt(canvas.Width()-8, maxInt(36, utilities.Width(state.Toast)+6))
	x := canvas.Width() - width - 2
	y := canvas.Height() - layout.Footer.H - 3
	if y < 2 {
		y = 2
	}
	panel := canvas.Sub(x, y, width, 3)
	style := Style{Fg: theme.Text, Bg: theme.PanelAlt}
	color := theme.Accent
	switch state.ToastLevel {
	case "warn":
		color = theme.Warn
	case "error":
		color = theme.Bad
	case "good":
		color = theme.Good
	}
	panel.Fill(panel.Bounds(), style)
	panel.Box(panel.Bounds(), Style{Fg: color, Bg: theme.PanelAlt}, "")
	panel.Text(2, 1, utilities.Truncate(state.Toast, width-4), Style{Fg: color, Bg: theme.PanelAlt, Bold: true})
}

func drawHelp(canvas *Canvas, state FrameState, theme Theme) {
	width := minInt(94, canvas.Width()-6)
	height := minInt(30, canvas.Height()-4)
	if width < 46 || height < 14 {
		drawCompactHelp(canvas, theme)
		return
	}
	x := (canvas.Width() - width) / 2
	y := (canvas.Height() - height) / 2
	panel := canvas.Sub(x, y, width, height)
	panel.Fill(panel.Bounds(), Style{Bg: theme.PanelAlt})
	panel.BoxDouble(panel.Bounds(), Style{Fg: theme.Accent, Bg: theme.PanelAlt}, "OPERATOR MANUAL // F1")

	leftWidth := width/2 - 2
	rightX := width/2 + 1
	row := 1
	panel.Text(2, row, "KEYBOARD", Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
	panel.Text(rightX, row, "SENSOR STACK", Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
	row++

	bindings := [][2]string{
		{"ARROWS", "slew globe"},
		{"+ -", "zoom in / out"},
		{"SPACE", "pause auto-orbit"},
		{"V", "cycle shader"},
		{"1..9", "toggle sensor layer"},
		{"TAB", "focus globe/sensors/wire"},
		{"T / SHIFT+T", "next / previous target"},
		{"ENTER", "lock selected signal"},
		{"F", "follow locked target"},
		{"C", "centre on hottest signal"},
		{"G / /", "goto or command palette"},
		{"R / SHIFT+R", "sync layer / all layers"},
		{"P", "pause feed refreshes"},
		{"N", "world news wire"},
		{"S", "snapshot SVG"},
		{"E", "export brief"},
		{"O", "open sensor URL"},
		{"0", "reset view"},
		{"Q / CTRL-C", "abort console"},
	}

	legendStart := row
	for index, binding := range bindings {
		if row >= height-3 {
			break
		}
		panel.Text(2, row, binding[0], Style{Fg: theme.Text, Bg: theme.PanelAlt})
		panel.Text(18, row, binding[1], Style{Fg: theme.Dim, Bg: theme.PanelAlt})
		row++
		_ = index
	}

	legendRow := legendStart
	for _, def := range model.DefaultLayers() {
		if legendRow >= height-3 {
			break
		}
		panel.Text(rightX, legendRow, string(def.Glyph), Style{Fg: theme.SensorColor(def.Color, 2), Bg: theme.PanelAlt})
		panel.Text(rightX+2, legendRow, def.Short, Style{Fg: theme.Text, Bg: theme.PanelAlt})
		kind := "STATIC"
		if def.Live {
			kind = "LIVE"
		}
		panel.Text(rightX+9, legendRow, kind, Style{Fg: theme.Border, Bg: theme.PanelAlt})
		legendRow++
	}
	legendRow += 1
	if legendRow < height-3 {
		panel.Text(rightX, legendRow, "SOURCE POLICY", Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
		legendRow++
		notes := []string{
			"Public OSINT only. Coordinates are display-grade,",
			"not targeting-grade. Live layers cache their last",
			"good payload and are labelled CACHED/OFFLINE.",
		}
		for _, note := range notes {
			if legendRow >= height-2 {
				break
			}
			panel.Text(rightX, legendRow, utilities.Truncate(note, width-rightX-4), Style{Fg: theme.Dim, Bg: theme.PanelAlt})
			legendRow++
		}
	}

	panel.Text(2, height-2, "F1 / ? / ESC CLOSE", Style{Fg: theme.Border, Bg: theme.PanelAlt})
	panel.TextRight(2, height-2, width-4, "QIANLIYAN // 千里眼", Style{Fg: theme.Border, Bg: theme.PanelAlt})
	_ = leftWidth
}

func drawCompactHelp(canvas *Canvas, theme Theme) {
	width := canvas.Width() - 4
	if width < 20 {
		width = canvas.Width()
	}
	height := minInt(12, canvas.Height()-2)
	x := (canvas.Width() - width) / 2
	y := 1
	panel := canvas.Sub(x, y, width, height)
	panel.Fill(panel.Bounds(), Style{Bg: theme.PanelAlt})
	panel.Box(panel.Bounds(), Style{Fg: theme.Accent, Bg: theme.PanelAlt}, "HELP")
	lines := []string{
		"ARROWS slew · +/- zoom · SPACE auto",
		"V shader · 1-9 sensors · TAB focus",
		"T target · F follow · C centre",
		"G goto · / command · R sync",
		"S snapshot · E brief · O open",
		"Q abort · ESC close",
	}
	for index, line := range lines {
		if index+1 >= height-1 {
			break
		}
		panel.Text(2, index+1, utilities.Truncate(line, width-4), Style{Fg: theme.Text, Bg: theme.PanelAlt})
	}
}

func defconFor(layers []model.LayerState) (int, string) {
	critical := 0
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			if entity.SeverityRank() >= 5 {
				critical++
			}
		}
	}
	switch {
	case critical >= 12:
		return 1, "1"
	case critical >= 6:
		return 2, "2"
	case critical >= 3:
		return 3, "3"
	case critical >= 1:
		return 4, "4"
	default:
		return 5, "5"
	}
}

func linkCounts(layers []model.LayerState) (active, total int) {
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		total++
		if layer.Healthy() {
			active++
		}
	}
	return active, total
}

func formatMission(elapsed time.Duration) string {
	hours := int(elapsed.Hours())
	minutes := int(elapsed.Minutes()) % 60
	seconds := int(elapsed.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}

// drawBoot is the cold-start sequence: wordmark, sensor acquisition checklist,
// and a progress bar that advances as background feeds resolve.
func drawBoot(canvas *Canvas, theme Theme, state FrameState) {
	width, height := canvas.Width(), canvas.Height()
	canvas.Fill(canvas.Bounds(), Style{Bg: theme.BG})

	// Border + corner brackets.
	canvas.Brackets(canvas.Bounds(), Style{Fg: theme.Border, Bg: theme.BG}, 3)

	logo := []string{
		" ██████╗ ██╗  █████╗  ███╗   ██╗ ██╗       ██╗ ██╗   ██╗  █████╗  ███╗   ██╗",
		"██╔═══██╗██║ ██╔══██╗ ████╗  ██║ ██║       ██║ ╚██╗ ██╔╝ ██╔══██╗ ████╗  ██║",
		"██║   ██║██║ ███████║ ██╔██╗ ██║ ██║       ██║  ╚████╔╝  ███████║ ██╔██╗ ██║",
		"██║▄▄ ██║██║ ██╔══██║ ██║╚██╗██║ ██║       ██║   ╚██╔╝   ██╔══██║ ██║╚██╗██║",
		"╚██████╔╝██║ ██║  ██║ ██║ ╚████║ ███████╗  ██║    ██║    ██║  ██║ ██║ ╚████║",
		" ╚══▀▀═╝ ╚═╝ ╚═╝  ╚═╝ ╚═╝  ╚═══╝ ╚══════╝  ╚═╝    ╚═╝    ╚═╝  ╚═╝ ╚═╝  ╚═══╝",
	}
	logoWidth := utilities.Width(logo[0])
	logoTop := 2

	if width >= logoWidth+8 && height >= 24 {
		for index, line := range logo {
			canvas.Center(0, logoTop+index, width, line, Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
		}
	} else {
		canvas.Center(0, logoTop, width, "QIANLIYAN", Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
		logoWidth = utilities.Width("QIANLIYAN")
	}

	subtitleY := logoTop + 7
	if height < 24 {
		subtitleY = logoTop + 2
	}
	canvas.Center(0, subtitleY, width, "千里眼 // QIANLIYAN", Style{Fg: theme.Text, Bg: theme.BG, Bold: true})
	canvas.Center(0, subtitleY+1, width, constants.TAGLINE, Style{Fg: theme.Dim, Bg: theme.BG})
	canvas.Center(0, subtitleY+2, width, constants.VersionLabel()+"  ·  "+strings.ToUpper(constants.DeveloperMetadata.Organisation),
		Style{Fg: theme.Border, Bg: theme.BG})

	// Acquisition checklist. Only enabled sensors are listed: showing five
	// deliberately-disabled layers would leave the progress bar stuck at 55%.
	enabledLayers := make([]model.LayerState, 0, len(state.Layers))
	for _, layer := range state.Layers {
		if layer.Enabled {
			enabledLayers = append(enabledLayers, layer)
		}
	}
	listTop := subtitleY + 4
	boxWidth := minInt(76, width-8)
	if boxWidth < 30 {
		boxWidth = width - 4
	}
	boxX := (width - boxWidth) / 2
	boxHeight := minInt(len(enabledLayers)+4, height-listTop-3)
	if boxHeight < 5 {
		boxHeight = 5
	}
	panel := canvas.Sub(boxX, listTop, boxWidth, boxHeight)
	panel.Fill(panel.Bounds(), Style{Bg: theme.Panel})
	panel.Box(panel.Bounds(), Style{Fg: theme.Border, Bg: theme.Panel}, "SENSOR ACQUISITION")

	resolved := 0
	total := len(enabledLayers)
	if total == 0 {
		total = 1
	}
	for index, layer := range enabledLayers {
		row := index + 1
		if row >= boxHeight-2 {
			break
		}
		def := layer.Def
		glyphStyle := Style{Fg: theme.SensorColor(def.Color, 2), Bg: theme.Panel}
		panel.Text(2, row, string(def.Glyph), glyphStyle)
		label := utilities.Truncate(def.Label, 14)
		panel.Text(4, row, utilities.PadRight(label, 15), Style{Fg: theme.Text, Bg: theme.Panel})

		status := "OFFLINE"
		statusStyle := Style{Fg: theme.Dim, Bg: theme.Panel}
		if state.InFlight[def.ID] {
			status = "ACQUIRING"
			statusStyle.Fg = theme.Info
			statusStyle.Bold = true
		} else {
			switch layer.Status {
			case model.StatusActive:
				status = fmt.Sprintf("LOCKED  %s", utilities.HumanInt(layer.Count()))
				statusStyle.Fg = theme.Good
				resolved++
			case model.StatusCached:
				status = fmt.Sprintf("CACHED  %s", utilities.HumanInt(layer.Count()))
				statusStyle.Fg = theme.Warn
				resolved++
			case model.StatusOffline:
				status = "NO SIGNAL"
				statusStyle.Fg = theme.Bad
				resolved++
			case model.StatusStandby, model.StatusDisabled:
				status = "STANDBY"
				statusStyle.Fg = theme.Dim
				if !def.Live {
					resolved++
				}
			}
		}
		panel.TextRight(2, row, boxWidth-4, status, statusStyle)
	}

	// Progress bar.
	ratio := 0.0
	if total > 0 {
		ratio = float64(resolved) / float64(total)
	}
	barWidth := boxWidth - 10
	if barWidth < 4 {
		barWidth = 4
	}
	barY := boxHeight - 2
	filled := int(math.Round(ratio * float64(barWidth)))
	for index := 0; index < barWidth; index++ {
		char := '░'
		style := Style{Fg: theme.BorderDim, Bg: theme.Panel}
		if index < filled {
			char = '█'
			style.Fg = theme.Accent
		}
		panel.Set(2+index, barY, char, style)
	}
	panel.Text(3+barWidth, barY, fmt.Sprintf("%3.0f%%", ratio*100), Style{Fg: theme.Dim, Bg: theme.Panel})

	// Mission flavour under the acquisition card. It fills the dead space on a
	// tall terminal and reinforces the product's provenance.
	infoY := listTop + boxHeight + 2
	if infoY < height-3 {
		canvas.Center(0, infoY, width, "“THE ALL-SEEING EYE NEVER BLINKS.”", Style{Fg: theme.Border, Bg: theme.BG, Italic: true})
	}
	if infoY+1 < height-3 {
		canvas.Center(0, infoY+1, width, "OPENSKY · CELESTRAK · USGS · NASA EONET · NOAA", Style{Fg: theme.BorderDim, Bg: theme.BG})
	}

	// Blinking prompt.
	prompt := "PRESS ESC TO SKIP BOOT"
	if state.Frame/5%2 == 0 {
		canvas.Center(0, height-2, width, prompt, Style{Fg: theme.Accent, Bg: theme.BG, Bold: true})
	}
}

// drawWireOverlay gives narrow terminals access to the intelligence wire. At
// <94 columns the right inspector is hidden, so focusing the wire opens this
// modal instead of leaving the operator with no visible target list.
func drawWireOverlay(canvas *Canvas, layout Layout, state FrameState, theme Theme) {
	width := minInt(68, canvas.Width()-6)
	height := minInt(20, canvas.Height()-6)
	if width < 30 || height < 8 {
		return
	}
	x := (canvas.Width() - width) / 2
	y := (canvas.Height() - height) / 2
	panel := canvas.Sub(x, y, width, height)
	panel.Fill(panel.Bounds(), Style{Bg: theme.PanelAlt})
	panel.BoxDouble(panel.Bounds(), Style{Fg: theme.Accent, Bg: theme.PanelAlt}, "INTEL WIRE // ↑↓ ENTER ESC")

	signals := state.Wire
	selected := clampIndex(state.SelectedWire, len(signals))
	listHeight := height - 3
	start := 0
	if len(signals) > listHeight {
		start = selected - listHeight/2
		if start < 0 {
			start = 0
		}
		if start+listHeight > len(signals) {
			start = len(signals) - listHeight
		}
	}
	if len(signals) == 0 {
		panel.Text(2, 2, "NO ACTIVE SIGNALS", Style{Fg: theme.Dim, Bg: theme.PanelAlt})
		return
	}
	for offset := 0; offset < listHeight && start+offset < len(signals); offset++ {
		index := start + offset
		signal := signals[index]
		row := 1 + offset
		bg := theme.PanelAlt
		if index == selected {
			panel.Fill(Rect{X: 1, Y: row, W: width - 2, H: 1}, Style{Bg: theme.Panel})
			bg = theme.Panel
		}
		panel.Text(2, row, signal.Time.UTC().Format("15:04"), Style{Fg: theme.Border, Bg: bg})
		panel.Text(9, row, utilities.PadRight(signal.Code, 4), Style{Fg: theme.SeverityColor(signal.Severity), Bg: bg, Bold: true})
		panel.Text(14, row, utilities.Truncate(signal.Text, width-16), Style{Fg: theme.Text, Bg: bg})
	}
}

func headlineColor(category string, theme Theme) string {
	switch category {
	case "CONFLICT":
		return theme.Bad
	case "DISASTER":
		return theme.Warn
	case "CYBER":
		return theme.Accent2
	case "HUMANITARIAN":
		return theme.Info
	case "POLITICAL":
		return theme.Accent
	case "ECONOMY":
		return theme.Good
	default:
		return theme.Dim
	}
}

// drawNewsTicker is the ambient world-news line. It cycles independently of the
// signal ticker; N opens the full wire.
func drawNewsTicker(canvas *Canvas, rect Rect, state FrameState, theme Theme) {
	if rect.Empty() {
		return
	}
	canvas.Fill(Rect{X: rect.X, Y: rect.Y, W: rect.W, H: 1}, Style{Bg: theme.PanelAlt})
	label := "NEWSWIRE"
	x := canvas.Text(rect.X+1, rect.Y, label, Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})

	right := "N  ALL"
	rightWidth := utilities.Width(right)
	rightX := rect.X + rect.W - rightWidth - 1
	if rightX > x+8 {
		canvas.Text(rightX, rect.Y, right, Style{Fg: theme.Border, Bg: theme.PanelAlt})
	}

	available := rightX - x - 3
	if available < 10 {
		return
	}
	if len(state.Headlines) == 0 {
		message := "ACQUIRING WORLD NEWS…"
		if state.NewsError != "" {
			message = "NEWSWIRE OFFLINE · PRESS N FOR DETAIL"
		}
		canvas.Text(x+2, rect.Y, utilities.Truncate(message, available), Style{Fg: theme.Dim, Bg: theme.PanelAlt})
		return
	}
	headline := state.Headlines[clampIndex(state.NewsIndex, len(state.Headlines))]
	prefix := headline.Source + " · " + headline.Category + " · "
	x = canvas.Text(x+2, rect.Y, utilities.Truncate(prefix, available), Style{Fg: headlineColor(headline.Category, theme), Bg: theme.PanelAlt})
	remaining := rightX - x - 2
	if remaining > 5 {
		canvas.Text(x, rect.Y, utilities.Truncate(headline.Title, remaining), Style{Fg: theme.Text, Bg: theme.PanelAlt})
	}
}

// drawNewsOverlay is the full world wire: source, category, timestamp and
// headline, with the article URL opened only on explicit confirmation.
func drawNewsOverlay(canvas *Canvas, state FrameState, theme Theme) {
	width := minInt(96, canvas.Width()-6)
	height := minInt(30, canvas.Height()-6)
	if desired := len(state.Headlines) + 6; desired < height {
		height = desired
	}
	if height < 14 {
		height = 14
	}
	if width < 40 || height < 10 {
		return
	}
	x := (canvas.Width() - width) / 2
	y := (canvas.Height() - height) / 2
	panel := canvas.Sub(x, y, width, height)
	panel.Fill(panel.Bounds(), Style{Bg: theme.PanelAlt})
	title := "NEWSWIRE // WORLD INTELLIGENCE"
	if state.Demo {
		title = "NEWSWIRE // DEMO WIRE"
	}
	panel.BoxDouble(panel.Bounds(), Style{Fg: theme.Accent, Bg: theme.PanelAlt}, title)

	header := "TIME  SOURCE       CATEGORY     HEADLINE"
	panel.Text(2, 1, header, Style{Fg: theme.Border, Bg: theme.PanelAlt})
	panel.HLine(2, 2, width-4, '─', Style{Fg: theme.BorderDim, Bg: theme.PanelAlt})

	listHeight := height - 5
	if listHeight < 3 {
		listHeight = 3
	}
	if len(state.Headlines) == 0 {
		message := "ACQUIRING WORLD NEWS…"
		if state.NewsError != "" {
			message = "NO HEADLINES — " + state.NewsError
		}
		for index, line := range utilities.Wrap(message, width-8) {
			if index >= listHeight {
				break
			}
			panel.Text(2, 3+index, line, Style{Fg: theme.Dim, Bg: theme.PanelAlt})
		}
	} else {
		cursor := clampIndex(state.NewsCursor, len(state.Headlines))
		start := 0
		if len(state.Headlines) > listHeight {
			start = cursor - listHeight/2
			if start < 0 {
				start = 0
			}
			if start+listHeight > len(state.Headlines) {
				start = len(state.Headlines) - listHeight
			}
		}
		for offset := 0; offset < listHeight && start+offset < len(state.Headlines); offset++ {
			index := start + offset
			headline := state.Headlines[index]
			row := 3 + offset
			bg := theme.PanelAlt
			if index == cursor {
				panel.Fill(Rect{X: 1, Y: row, W: width - 2, H: 1}, Style{Bg: theme.Panel})
				bg = theme.Panel
			}
			when := utilities.FormatHeadlineTime(headline.Published)
			panel.Text(2, row, when, Style{Fg: theme.Border, Bg: bg})
			panel.Text(8, row, utilities.PadRight(utilities.Truncate(headline.Source, 11), 11), Style{Fg: theme.Text, Bg: bg})
			panel.Text(20, row, utilities.PadRight(utilities.Truncate(headline.Category, 11), 11), Style{Fg: headlineColor(headline.Category, theme), Bg: bg, Bold: true})
			panel.Text(32, row, utilities.Truncate(headline.Title, width-35), Style{Fg: theme.Text, Bg: bg})
		}
	}

	footer := "↑↓ MOVE   ENTER OPEN   R REFRESH   ESC CLOSE"
	panel.Text(2, height-2, footer, Style{Fg: theme.Border, Bg: theme.PanelAlt})
	right := fmt.Sprintf("%d ITEMS", len(state.Headlines))
	if state.NewsUpdated != (time.Time{}) {
		right += " · " + utilities.FormatAge(time.Since(state.NewsUpdated))
	}
	panel.TextRight(2, height-2, width-4, right, Style{Fg: theme.Border, Bg: theme.PanelAlt})
}
