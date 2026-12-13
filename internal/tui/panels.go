package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Left rail: sensor stack, live counts, and the selected layer's link detail.
func drawLayerRail(canvas *Canvas, rect Rect, state FrameState, theme Theme) {
	if rect.Empty() {
		return
	}
	panel := canvas.Sub(rect.X, rect.Y, rect.W, rect.H)
	active := 0
	for _, layer := range state.Layers {
		if layer.Enabled {
			active++
		}
	}
	title := fmt.Sprintf("SENSORS %d/%d", active, len(state.Layers))
	if rect.W >= 28 {
		title = fmt.Sprintf("SENSORS // %d ACTIVE", active)
	}
	panel.Box(panel.Bounds(), Style{Fg: theme.Border, Bg: theme.Panel}, title)

	inner := panel.Sub(1, 1, rect.W-2, rect.H-2)
	if inner.Width() < 8 || inner.Height() < 4 {
		return
	}

	width := inner.Width()
	selected := clampIndex(state.SelectedLayer, len(state.Layers))
	sourceRows := 0
	compactSource := false
	switch {
	case inner.Height() >= 20:
		sourceRows = 5
	case inner.Height() >= 15:
		sourceRows = 3
		compactSource = true
	}
	listRows := inner.Height() - 2 - sourceRows
	if listRows < 3 {
		sourceRows = 0
		compactSource = false
		listRows = inner.Height() - 2
	}
	if listRows < 1 {
		listRows = 1
	}

	start := 0
	if len(state.Layers) > listRows {
		start = selected - listRows/2
		if start < 0 {
			start = 0
		}
		if start+listRows > len(state.Layers) {
			start = len(state.Layers) - listRows
		}
	}
	end := minInt(len(state.Layers), start+listRows)

	inner.Text(1, 0, "SENSORS", Style{Fg: theme.Border, Bg: theme.Panel})
	rangeLabel := "TRK"
	if len(state.Layers) > listRows {
		rangeLabel = fmt.Sprintf("%d-%d/%d", start+1, end, len(state.Layers))
	}
	inner.TextRight(0, 0, width-1, rangeLabel, Style{Fg: theme.Border, Bg: theme.Panel})
	inner.HLine(0, 1, width, '─', Style{Fg: theme.BorderDim, Bg: theme.Panel})

	for index := start; index < end; index++ {
		layer := state.Layers[index]
		row := 2 + index - start
		def := layer.Def
		if def.ID == "" {
			if fallback, ok := model.LayerByID(layer.Def.ID); ok {
				def = fallback
			}
		}
		isSelected := index == selected
		if isSelected {
			inner.Fill(Rect{X: 0, Y: row, W: width, H: 1}, Style{Bg: theme.PanelAlt})
			inner.Set(0, row, '▌', Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
		}

		checkboxStyle := Style{Fg: theme.Dim, Bg: theme.Panel}
		box := "[ ]"
		if layer.Enabled {
			box = "[x]"
			checkboxStyle.Fg = theme.Accent
		}
		if isSelected {
			checkboxStyle.Bg = theme.PanelAlt
		}
		inner.Text(1, row, box, checkboxStyle)

		glyphStyle := Style{Fg: theme.SensorColor(def.Color, layerSeverity(layer)), Bg: theme.Panel}
		if !layer.Enabled {
			glyphStyle.Fg = theme.BorderDim
		}
		if isSelected {
			glyphStyle.Bg = theme.PanelAlt
		}
		inner.Text(5, row, string(def.Glyph), glyphStyle)

		label := def.Label
		if width < 24 {
			label = def.Short
		}
		labelStyle := Style{Fg: theme.Text, Bg: theme.Panel}
		if !layer.Enabled {
			labelStyle.Fg = theme.Dim
		}
		if isSelected {
			labelStyle.Bg = theme.PanelAlt
			labelStyle.Bold = true
		}
		labelWidth := width - 7 - 7
		if labelWidth > 0 {
			inner.Text(7, row, utilities.Truncate(label, labelWidth), labelStyle)
		}

		dot := "●"
		dotStyle := Style{Fg: statusColor(layer.Status, theme), Bg: theme.Panel}
		if isSelected {
			dotStyle.Bg = theme.PanelAlt
		}
		inner.Text(width-6, row, dot, dotStyle)

		countText := utilities.HumanInt(layer.Count())
		if state.InFlight[layer.Def.ID] {
			countText = "···"
		}
		countStyle := Style{Fg: theme.Text, Bg: theme.Panel}
		if !layer.Enabled {
			countStyle.Fg = theme.BorderDim
		}
		if isSelected {
			countStyle.Bg = theme.PanelAlt
			countStyle.Bold = true
		}
		inner.TextRight(0, row, width-1, utilities.Truncate(countText, 5), countStyle)
	}

	if sourceRows > 0 && selected < len(state.Layers) {
		listEnd := 2 + (end - start)
		dividerRow := listEnd
		sourceStart := inner.Height() - sourceRows
		if dividerRow < sourceStart {
			inner.HLine(0, dividerRow, width, '─', Style{Fg: theme.BorderDim, Bg: theme.Panel})
			sourceStart = dividerRow + 1
		}
		drawSourceBlock(inner, sourceStart, state.Layers[selected], state, theme, compactSource)
	}
}

func drawSourceBlock(inner *Canvas, startRow int, layer model.LayerState, state FrameState, theme Theme, compact bool) {
	width := inner.Width()
	row := startRow
	labelStyle := Style{Fg: theme.Border, Bg: theme.Panel}
	valueStyle := Style{Fg: theme.Dim, Bg: theme.Panel}

	source := layer.Source
	if source == "" {
		source = layer.Def.Source
	}
	if source == "" {
		source = "embedded"
	}
	inner.Text(0, row, "SRC", labelStyle)
	inner.Text(4, row, utilities.Truncate(source, width-4), valueStyle)
	row++

	status := string(layer.Status)
	if state.InFlight[layer.Def.ID] {
		status = "ACQUIRING"
	}
	statusStyle := Style{Fg: statusColor(layer.Status, theme), Bg: theme.Panel, Bold: true}
	inner.Text(0, row, "LINK", labelStyle)
	inner.Text(5, row, status, statusStyle)
	age := "—"
	if !layer.LastSuccess.IsZero() {
		age = utilities.FormatAge(time.Since(layer.LastSuccess))
	}
	if width > 20 {
		inner.Text(5+utilities.Width(status)+1, row, age, valueStyle)
	}
	row++

	ao := fmt.Sprintf("%.1f/%.1f Z%.2f", state.View.Lat, state.View.Lon, state.View.Zoom)
	if compact {
		inner.Text(0, row, "AO", labelStyle)
		inner.Text(3, row, utilities.Truncate(ao, width-3), valueStyle)
		return
	}

	inner.Text(0, row, "TRK", labelStyle)
	inner.Text(4, row, utilities.HumanInt(layer.Count())+" tracks", valueStyle)
	row++

	inner.Text(0, row, "AO", labelStyle)
	inner.Text(3, row, utilities.Truncate(ao, width-3), valueStyle)
	row++

	if layer.LastError != "" && row < inner.Height() {
		inner.Text(0, row, "ERR", Style{Fg: theme.Bad, Bg: theme.Panel})
		inner.Text(4, row, utilities.Truncate(layer.LastError, width-4), Style{Fg: theme.Bad, Bg: theme.Panel})
		return
	}
	if row < inner.Height() {
		hint := "TAB  FOCUS SENSORS"
		if state.Focus == FocusLayers {
			hint = "↑↓ SELECT · SPACE TOGGLE"
		}
		inner.Text(0, row, utilities.Truncate(hint, width), Style{Fg: theme.Border, Bg: theme.Panel})
	}
}

func layerSeverity(layer model.LayerState) int {
	max := 1
	for _, entity := range layer.Entities {
		if severity := entity.SeverityRank(); severity > max {
			max = severity
		}
	}
	return max
}

func statusColor(status model.LayerStatus, theme Theme) string {
	switch status {
	case model.StatusActive:
		return theme.Good
	case model.StatusCached:
		return theme.Warn
	case model.StatusAcquiring:
		return theme.Info
	case model.StatusOffline:
		return theme.Bad
	case model.StatusDisabled:
		return theme.BorderDim
	default:
		return theme.Dim
	}
}

// Right pane: target inspector on top, intelligence wire below.
func drawInspector(canvas *Canvas, rect Rect, state FrameState, theme Theme) {
	if rect.Empty() {
		return
	}
	panel := canvas.Sub(rect.X, rect.Y, rect.W, rect.H)
	title := "TACTICAL PICTURE"
	if state.Selected != nil {
		title = "TARGET LOCK"
	}
	panel.Box(panel.Bounds(), Style{Fg: theme.Border, Bg: theme.Panel}, title)

	inner := panel.Sub(1, 1, rect.W-2, rect.H-2)
	if inner.Width() < 10 || inner.Height() < 6 {
		return
	}

	wireHeight := inner.Height() / 3
	if state.Selected == nil {
		wireHeight = inner.Height() * 45 / 100
	}
	if wireHeight < 5 {
		wireHeight = 5
	}
	if wireHeight > inner.Height()-5 {
		wireHeight = inner.Height() - 5
	}
	if wireHeight < 3 {
		wireHeight = 3
	}
	topHeight := inner.Height() - wireHeight - 1
	if topHeight < 4 {
		topHeight = 4
	}
	top := inner.Sub(0, 0, inner.Width(), topHeight)
	drawTargetBlock(top, state, theme)

	dividerRow := topHeight
	inner.HLine(0, dividerRow, inner.Width(), '─', Style{Fg: theme.BorderDim, Bg: theme.Panel})
	wire := inner.Sub(0, dividerRow+1, inner.Width(), inner.Height()-dividerRow-1)
	drawWire(wire, state, theme)
}

func drawTargetBlock(canvas *Canvas, state FrameState, theme Theme) {
	width := canvas.Width()
	height := canvas.Height()
	if width < 8 || height < 3 {
		return
	}

	if state.Selected == nil {
		canvas.Text(0, 0, "NO TARGET LOCKED", Style{Fg: theme.Warn, Bg: theme.Panel, Bold: true})
		canvas.Text(0, 1, "T  ACQUIRE NEXT SIGNAL", Style{Fg: theme.Dim, Bg: theme.Panel})
		if height > 4 {
			canvas.Text(0, 2, "/  TARGET <QUERY>", Style{Fg: theme.Dim, Bg: theme.Panel})
		}
		row := 2
		if height > 4 {
			row++
		}
		row = drawDivider(canvas, row, width, theme)

		point := model.LatLon{Lat: state.View.Lat, Lon: state.View.Lon}
		kv(canvas, row, width, "POS", geo.FormatLatLon(point), theme)
		row++
		kv(canvas, row, width, "GRID", geo.GridRef(point), theme)
		row++
		kv(canvas, row, width, "ZOOM", fmt.Sprintf("%.2f · limb %.0f°", state.View.Zoom, geo.Limb(state.View.Zoom)), theme)
		row++
		kv(canvas, row, width, "HEMI", hemisphere(point), theme)
		row++

		row = drawDivider(canvas, row, width, theme)
		if row < height {
			canvas.Text(0, row, "THREAT PICTURE", Style{Fg: theme.Border, Bg: theme.Panel})
			row++
		}
		sev5, sev4, sev3 := severityCounts(state.Layers)
		if row < height {
			canvas.Text(0, row, "S5", Style{Fg: theme.Bad, Bg: theme.Panel, Bold: true})
			canvas.Text(3, row, fmt.Sprintf("%-4d", sev5), Style{Fg: theme.Text, Bg: theme.Panel})
			canvas.Text(8, row, "S4", Style{Fg: theme.Warn, Bg: theme.Panel})
			canvas.Text(11, row, fmt.Sprintf("%-4d", sev4), Style{Fg: theme.Text, Bg: theme.Panel})
			canvas.Text(16, row, "S3", Style{Fg: theme.Accent2, Bg: theme.Panel})
			canvas.Text(19, row, fmt.Sprintf("%d", sev3), Style{Fg: theme.Text, Bg: theme.Panel})
			row++
		}
		defcon, label := defconFor(state.Layers)
		if row < height {
			canvas.Text(0, row, "DEFCON", Style{Fg: theme.Border, Bg: theme.Panel})
			canvas.Text(7, row, label, Style{Fg: theme.SeverityColor(6 - defcon), Bg: theme.Panel, Bold: true})
			canvas.Text(10, row, "OSINT-DERIVED", Style{Fg: theme.BorderDim, Bg: theme.Panel})
			row++
		}

		row = drawDivider(canvas, row, width, theme)
		active, total := linkCounts(state.Layers)
		if row < height {
			kv(canvas, row, width, "LINK", fmt.Sprintf("%d/%d layers healthy", active, total), theme)
			row++
		}

		// Fill the remaining inspector space with a per-sensor track mix. It
		// answers "what am I looking at" without opening the layer rail.
		row = drawDivider(canvas, row, width, theme)
		if row < height {
			canvas.Text(0, row, "SENSOR MIX", Style{Fg: theme.Border, Bg: theme.Panel})
			row++
		}
		type layerCount struct {
			def   model.LayerDef
			count int
		}
		counts := make([]layerCount, 0, len(state.Layers))
		for _, layer := range state.Layers {
			if layer.Enabled {
				counts = append(counts, layerCount{def: layer.Def, count: layer.Count()})
			}
		}
		sort.SliceStable(counts, func(i, j int) bool {
			if counts[i].count != counts[j].count {
				return counts[i].count > counts[j].count
			}
			return counts[i].def.ID < counts[j].def.ID
		})
		parts := make([]string, 0, len(counts))
		for _, entry := range counts {
			parts = append(parts, fmt.Sprintf("%s %s", entry.def.Short, utilities.HumanInt(entry.count)))
		}
		for _, line := range utilities.Wrap(strings.Join(parts, " · "), width) {
			if row >= height {
				break
			}
			canvas.Text(0, row, line, Style{Fg: theme.Dim, Bg: theme.Panel})
			row++
		}
		return
	}

	entity := *state.Selected
	def, _ := model.LayerByID(entity.Layer)
	glyphStyle := Style{Fg: theme.SensorColor(def.Color, entity.SeverityRank()), Bg: theme.Panel, Bold: true}
	canvas.Text(0, 0, string(glyphFor(entity)), glyphStyle)
	canvas.Text(2, 0, strings.ToUpper(string(entity.Kind)), Style{Fg: theme.Dim, Bg: theme.Panel})
	severityText := fmt.Sprintf("SEV %d", entity.SeverityRank())
	canvas.TextRight(0, 0, width, severityText, Style{Fg: theme.SeverityColor(entity.SeverityRank()), Bg: theme.Panel, Bold: true})

	row := 1
	canvas.Text(0, row, utilities.Truncate(entity.Label, width), Style{Fg: theme.Accent, Bg: theme.Panel, Bold: true})
	row++
	if entity.Detail != "" && row < height {
		canvas.Text(0, row, utilities.Truncate(entity.Detail, width), Style{Fg: theme.Text, Bg: theme.Panel})
		row++
	}
	row = drawDivider(canvas, row, width, theme)

	point := entity.Position()
	kv(canvas, row, width, "POS", geo.FormatLatLon(point), theme)
	row++
	if row < height {
		kv(canvas, row, width, "GRID", geo.GridRef(point), theme)
		row++
	}
	if entity.Altitude > 0 && row < height {
		kv(canvas, row, width, "ALT", geo.FormatAltitude(entity.Altitude)+fmt.Sprintf(" / %.1f km", entity.Altitude/1000), theme)
		row++
	}
	if entity.Speed > 0 && row < height {
		kv(canvas, row, width, "SPD", geo.FormatSpeed(entity.Speed)+fmt.Sprintf(" / %s", geo.Compass(entity.Heading)), theme)
		row++
	}
	if entity.Magnitude > 0 && row < height {
		kv(canvas, row, width, "MAG", fmt.Sprintf("M%.1f", entity.Magnitude), theme)
		row++
	}
	if entity.Updated.IsZero() {
		if row < height {
			kv(canvas, row, width, "AGE", "static catalog", theme)
			row++
		}
	} else if row < height {
		kv(canvas, row, width, "AGE", utilities.FormatAge(time.Since(entity.Updated))+" ago", theme)
		row++
	}

	source := entity.Meta["src"]
	if source == "" {
		source = entity.Meta["source"]
	}
	if source == "" {
		source = def.Source
	}
	if source != "" && row < height {
		kv(canvas, row, width, "SRC", source, theme)
		row++
	}

	metaKeys := make([]string, 0, len(entity.Meta))
	for key := range entity.Meta {
		switch key {
		case "src", "source", "mil":
			continue
		}
		metaKeys = append(metaKeys, key)
	}
	sort.Strings(metaKeys)
	for _, key := range metaKeys {
		if row >= height-1 {
			break
		}
		value := entity.Meta[key]
		if key == "note" || key == "area" {
			value = utilities.Truncate(value, width-8)
		}
		if utilities.Width(value) > width-8 {
			value = utilities.Truncate(value, width-8)
		}
		kv(canvas, row, width, strings.ToUpper(key), value, theme)
		row++
	}

	if entity.Meta["mil"] == "1" {
		if row < height {
			canvas.Text(0, row, "MILITARY TRACK", Style{Fg: theme.Warn, Bg: theme.Panel, Bold: true})
			row++
		}
	}

	if entity.URL != "" && row < height {
		row = drawDivider(canvas, row, width, theme)
		if row < height {
			canvas.Text(0, row, "O  OPEN FEED", Style{Fg: theme.Accent, Bg: theme.Panel, Bold: true})
			row++
		}
		if row < height {
			canvas.Text(0, row, utilities.Truncate(entity.URL, width), Style{Fg: theme.Border, Bg: theme.Panel})
		}
	}
}

func drawWire(canvas *Canvas, state FrameState, theme Theme) {
	width := canvas.Width()
	height := canvas.Height()
	if width < 8 || height < 2 {
		return
	}
	signals := state.Wire
	canvas.Text(0, 0, "INTEL WIRE", Style{Fg: theme.Accent, Bg: theme.Panel, Bold: true})
	canvas.TextRight(0, 0, width, fmt.Sprintf("%d SIG", len(signals)), Style{Fg: theme.Border, Bg: theme.Panel})
	canvas.HLine(0, 1, width, '─', Style{Fg: theme.BorderDim, Bg: theme.Panel})

	listHeight := height - 2
	if listHeight < 1 {
		return
	}
	if len(signals) == 0 {
		canvas.Text(0, 2, "NO ACTIVE SIGNALS", Style{Fg: theme.Dim, Bg: theme.Panel})
		if height > 3 {
			canvas.Text(0, 3, "SENSORS NOMINAL", Style{Fg: theme.Border, Bg: theme.Panel})
		}
		return
	}

	selected := clampIndex(state.SelectedWire, len(signals))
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

	for offset := 0; offset < listHeight && start+offset < len(signals); offset++ {
		index := start + offset
		signal := signals[index]
		row := 2 + offset
		isSelected := index == selected && state.Focus == FocusWire

		if isSelected {
			canvas.Fill(Rect{X: 0, Y: row, W: width, H: 1}, Style{Bg: theme.PanelAlt})
		}
		bg := theme.Panel
		if isSelected {
			bg = theme.PanelAlt
		}
		bar := "│"
		if isSelected {
			bar = "▸"
		}
		canvas.Text(0, row, bar, Style{Fg: theme.SeverityColor(signal.Severity), Bg: bg, Bold: true})
		canvas.Text(1, row, signal.Time.UTC().Format("15:04"), Style{Fg: theme.Border, Bg: bg})
		code := utilities.PadRight(utilities.Truncate(signal.Code, 4), 4)
		canvas.Text(7, row, code, Style{Fg: theme.SeverityColor(signal.Severity), Bg: bg, Bold: true})
		textWidth := width - 12
		if textWidth > 0 {
			canvas.Text(12, row, utilities.Truncate(signal.Text, textWidth), Style{Fg: theme.Text, Bg: bg})
		}
	}
}

func drawDivider(canvas *Canvas, row, width int, theme Theme) int {
	if row >= canvas.Height() {
		return row
	}
	canvas.HLine(0, row, width, '─', Style{Fg: theme.BorderDim, Bg: theme.Panel})
	return row + 1
}

func kv(canvas *Canvas, row, width int, key, value string, theme Theme) {
	if row < 0 || row >= canvas.Height() {
		return
	}
	keyWidth := 5
	if width > 30 {
		keyWidth = 6
	}
	canvas.Text(0, row, utilities.PadRight(utilities.Truncate(key, keyWidth), keyWidth), Style{Fg: theme.Border, Bg: theme.Panel})
	canvas.Text(keyWidth, row, utilities.Truncate(value, width-keyWidth), Style{Fg: theme.Text, Bg: theme.Panel})
}

func severityCounts(layers []model.LayerState) (sev5, sev4, sev3 int) {
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			switch entity.SeverityRank() {
			case 5:
				sev5++
			case 4:
				sev4++
			case 3:
				sev3++
			}
		}
	}
	return
}

func hemisphere(point model.LatLon) string {
	ns := "N"
	if point.Lat < 0 {
		ns = "S"
	}
	ew := "E"
	if point.Lon < 0 {
		ew = "W"
	}
	return ns + ew
}

func clampIndex(index, length int) int {
	if length <= 0 {
		return 0
	}
	if index < 0 {
		return 0
	}
	if index >= length {
		return length - 1
	}
	return index
}
