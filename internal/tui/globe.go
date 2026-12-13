package tui

import (
	"fmt"
	"math"
	"sort"

	"github.com/ctkqiang/qianliyan/internal/data"
	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// Globe renderer.
//
// The projection is orthographic, the surface is sampled per terminal cell, and
// land/sea come from the embedded 0.5° mask. Every pixel is a cell: there is no
// image protocol, no sixel, no half-block trick that breaks in tmux. That is
// what makes this work over SSH and inside a 40-column Termux pane.
//
// Zoom grows the globe beyond the viewport rather than changing the camera FOV,
// so at 1.0 the disc fits the panel with an atmosphere ring, and at 3.0 the
// panel is inside a regional close-up.

// MarkerHit is one plotted entity, returned for hit testing and tests.
type MarkerHit struct {
	Entity model.Entity
	X, Y   int
	Layer  model.LayerID
}

type candidate struct {
	entity   model.Entity
	layer    model.LayerDef
	x, y     int
	priority int
}

// layerBudgets is the maximum number of markers the globe will plot for a
// layer at 1x zoom. The rail always shows the true track count; the globe is a
// situational display, not a scatter plot of four thousand glyphs. Limits rise
// as the operator zooms into a region.
var layerBudgets = map[model.LayerID]int{
	model.LayerAircraft:   160,
	model.LayerSatellites: 120,
	model.LayerSeismic:    160,
	model.LayerHazards:    80,
	model.LayerWeather:    90,
	model.LayerBases:      70,
	model.LayerPorts:      80,
	model.LayerCCTV:       60,
	model.LayerAirports:   80,
	model.LayerNoGo:       40,
	model.LayerConflicts:  40,
}

// markerLimit scales the layer budget with zoom. At the default hemisphere view
// aircraft is capped around 110 aircraft instead of 900; that is the difference
// between a readable continent and a wall of cyan triangles.
func markerLimit(id model.LayerID, zoom float64) int {
	base := layerBudgets[id]
	if base == 0 {
		base = 60
	}
	factor := 0.65
	switch {
	case zoom >= 3:
		factor = 1.6
	case zoom >= 2:
		factor = 1.25
	case zoom >= 1.4:
		factor = 1.0
	case zoom >= 1.15:
		factor = 0.85
	}
	limit := int(float64(base) * factor)
	if limit < 8 {
		limit = 8
	}
	return limit
}

// sampleForRender keeps the operator's target, high-severity events, military
// and emergency tracks, then takes an even stride through the remainder. First-N
// sampling was biased: OpenSky's array order clusters whole regions.
func sampleForRender(entities []model.Entity, limit int, selectedID string) []model.Entity {
	if limit <= 0 || len(entities) <= limit {
		return entities
	}
	urgent := make([]model.Entity, 0, minInt(limit, 64))
	rest := make([]model.Entity, 0, len(entities))

	for _, entity := range entities {
		if entity.ID == selectedID {
			urgent = append(urgent, entity)
			continue
		}
		if entity.SeverityRank() >= 4 || entity.Meta["mil"] == "1" || entity.Meta["emergency"] != "" {
			urgent = append(urgent, entity)
			continue
		}
		rest = append(rest, entity)
	}
	kept := make([]model.Entity, 0, limit)
	for _, entity := range urgent {
		if len(kept) >= limit {
			break
		}
		kept = append(kept, entity)
	}
	if len(kept) < limit && len(rest) > 0 {
		budget := limit - len(kept)
		if budget > len(rest) {
			budget = len(rest)
		}
		stride := float64(len(rest)) / float64(budget)
		for index := 0; index < budget; index++ {
			kept = append(kept, rest[int(float64(index)*stride)])
		}
	}
	return kept
}

// shouldPlot is the strategic-detail rule. At a hemisphere view the globe shows
// conflicts, satellites, high-severity hazards/quakes and military or emergency
// aircraft. Civil traffic and static infrastructure appear as the operator zooms
// in, which is how an ISR display stays readable at world scale.
func shouldPlot(entity model.Entity, zoom float64, selected bool) bool {
	if selected || entity.SeverityRank() >= 5 {
		return true
	}
	if entity.Meta["mil"] == "1" || entity.Meta["emergency"] != "" {
		return true
	}
	switch entity.Kind {
	case model.KindConflict:
		return true
	case model.KindSatellite:
		return true
	case model.KindAircraft:
		// Civil traffic is sampled and drawn as dots at world scale; the limit
		// keeps it from covering continents, while military/emergency tracks
		// keep their arrows.
		return true
	case model.KindQuake:
		if zoom >= 1.6 {
			return true
		}
		if zoom >= 1.15 {
			return entity.Magnitude >= 4.5
		}
		return entity.Magnitude >= 5.5
	case model.KindHazard:
		if zoom >= 1.6 {
			return true
		}
		return entity.SeverityRank() >= 4
	case model.KindBase:
		return zoom >= 1.25
	case model.KindPort, model.KindCamera, model.KindAirport, model.KindNoGo:
		return zoom >= 1.5
	case model.KindAlert:
		return zoom >= 1.15
	}
	return zoom >= 1.2
}

var layerRank = map[model.LayerID]int{
	model.LayerConflicts:  70,
	model.LayerSeismic:    60,
	model.LayerHazards:    55,
	model.LayerWeather:    50,
	model.LayerAircraft:   45,
	model.LayerSatellites: 40,
	model.LayerNoGo:       35,
	model.LayerBases:      30,
	model.LayerCCTV:       25,
	model.LayerPorts:      20,
	model.LayerAirports:   15,
}

// DrawGlobe renders the sphere and all enabled tracks into the canvas. The
// canvas is assumed to be a dedicated panel; the renderer fills it completely.
func DrawGlobe(canvas *Canvas, view model.View, theme Theme, layers []model.LayerState, selected *model.Entity, frame int) []MarkerHit {
	return drawGlobe(canvas, view, theme, layers, selected, frame, "")
}

// DrawGlobeWithFlag is the same renderer with a data-provenance badge (DEMO,
// OFFLINE) in the HUD. The flag is presentation only.
func DrawGlobeWithFlag(canvas *Canvas, view model.View, theme Theme, layers []model.LayerState, selected *model.Entity, frame int, flag string) []MarkerHit {
	return drawGlobe(canvas, view, theme, layers, selected, frame, flag)
}

func drawGlobe(canvas *Canvas, view model.View, theme Theme, layers []model.LayerState, selected *model.Entity, frame int, viewFlag string) []MarkerHit {
	width, height := canvas.Width(), canvas.Height()
	if width < 8 || height < 6 {
		return nil
	}

	canvas.Fill(canvas.Bounds(), Style{Bg: theme.Space})
	radiusCols, radiusRows := geo.ScreenRadius(width-2, height-2)
	zoom := view.Zoom
	if zoom < 0.65 {
		zoom = 0.65
	}
	if zoom > 6 {
		zoom = 6
	}
	cx := width / 2
	cy := height / 2
	globeRadius := float64(radiusCols) * zoom

	stepDegrees := geo.AngularStep(zoom, radiusCols)
	if stepDegrees < 0.05 {
		stepDegrees = 0.05
	}

	// ---- surface ---------------------------------------------------------
	// Two vertical samples per cell, composed as a half-block glyph. Terminal
	// cells are roughly twice as tall as they are wide, so this doubles the
	// globe's vertical resolution without any image protocol: ▀ keeps the top
	// colour in the foreground and the bottom colour in the background. It is
	// what turns a blocky land mask into a readable sphere.
	type surfaceSample struct {
		land  bool
		color string
	}
	sampleAt := func(nx, ny float64, scanline bool) (surfaceSample, bool) {
		sx := nx / zoom
		sy := ny / zoom
		r2 := sx*sx + sy*sy
		if r2 > 1 {
			return surfaceSample{}, false
		}
		point, ok := geo.Unproject(view, sx, sy)
		if !ok {
			return surfaceSample{}, false
		}
		depth := math.Sqrt(math.Max(0, 1-r2))
		light := math.Max(0, -0.52*sx+0.46*sy+0.72*depth)
		brightness := 0.14 + 0.86*light
		if scanline {
			brightness *= 0.92
		}

		land := data.IsLand(point.Lat, point.Lon)
		color := ""
		if land {
			color = Blend(theme.GlobeLandLow, theme.GlobeLandMid, clampFloat(brightness*1.35, 0, 1))
			color = Blend(color, theme.GlobeLandHigh, 0.12*brightness)
			if brightness < 0.10 {
				color = Shade(theme.GlobeLandLow, 0.55)
			}
		} else {
			color = Blend(theme.GlobeOceanDeep, theme.GlobeOcean, clampFloat(0.25+brightness*0.75, 0, 1))
			if brightness < 0.16 {
				color = theme.GlobeOceanDeep
			}
		}

		// A one-pixel atmospheric rim at the true limb. Only meaningful when
		// the disc fits inside the viewport; a zoomed-in map has no limb.
		if zoom <= 1.01 {
			radius := math.Sqrt(r2)
			if radius > 0.968 {
				intensity := clampFloat((radius-0.968)/0.032, 0, 1)
				color = Blend(color, theme.GlobeRim, 0.45*intensity)
			}
		}
		return surfaceSample{land: land, color: color}, true
	}

	gridColor := theme.GlobeGrid
	tolerance := math.Max(stepDegrees*0.65, 0.12)

	// Half-resolution terrain masks for the coastline pass. 0 = space/outside,
	// 1 = water, 2 = land.
	landTop := make([]int8, width*height)
	landBottom := make([]int8, width*height)

	for y := 0; y < height; y++ {
		scanline := theme.Scan && y%3 == 2
		for x := 0; x < width; x++ {
			nx := (float64(x) - float64(cx)) / float64(radiusCols)
			nyTop := (float64(cy) - (float64(y) + 0.25)) / float64(radiusRows)
			nyBottom := (float64(cy) - (float64(y) + 0.75)) / float64(radiusRows)
			midNy := (float64(cy) - (float64(y) + 0.5)) / float64(radiusRows)

			top, topOK := sampleAt(nx, nyTop, scanline)
			bottom, bottomOK := sampleAt(nx, nyBottom, scanline)
			screenRadius := math.Hypot(nx, midNy)
			index := y*width + x
			if topOK {
				if top.land {
					landTop[index] = 2
				} else {
					landTop[index] = 1
				}
			}
			if bottomOK {
				if bottom.land {
					landBottom[index] = 2
				} else {
					landBottom[index] = 1
				}
			}

			if !topOK && !bottomOK {
				if screenRadius > zoom*1.055 {
					// Deterministic star field; it must not twinkle when the
					// globe rotates.
					if hash2D(x, y)%211 == 0 {
						canvas.Set(x, y, '·', Style{Fg: theme.BorderDim, Bg: theme.Space})
					} else if hash2D(x, y)%907 == 0 {
						canvas.Set(x, y, '+', Style{Fg: theme.BorderDim, Bg: theme.Space})
					}
					continue
				}
				if screenRadius <= zoom {
					// A cell whose centre is inside but both half-samples fall
					// outside: keep a single rim pixel so the edge is continuous.
					canvas.Set(x, y, '░', Style{Fg: Blend(theme.Space, theme.GlobeRim, 0.35), Bg: theme.Space})
					continue
				}
				distance := (screenRadius - zoom) / zoom
				switch {
				case distance <= 0.045:
					intensity := 1 - distance/0.045
					shade := Blend(theme.Space, theme.GlobeRim, 0.42*intensity)
					canvas.Set(x, y, '░', Style{Fg: shade, Bg: theme.Space})
				case distance <= 0.09 && hash2D(x, y)%2 == 0:
					canvas.Set(x, y, '·', Style{Fg: Shade(theme.GlobeRim, 0.30), Bg: theme.Space})
				case hash2D(x, y)%5 == 0:
					canvas.Set(x, y, '·', Style{Fg: Shade(theme.GlobeRim, 0.18), Bg: theme.Space})
				}
				continue
			}

			// Brighten the land half at a land/water boundary. At half-block
			// resolution this draws a clean coastline instead of a dither.
			if topOK && bottomOK && top.land != bottom.land {
				coast := Blend(theme.GlobeLandHigh, theme.GlobeRim, 0.30)
				if top.land {
					top.color = Blend(top.color, coast, 0.75)
				}
				if bottom.land {
					bottom.color = Blend(bottom.color, coast, 0.75)
				}
			}

			var fg, bg string
			switch {
			case topOK && bottomOK:
				fg, bg = top.color, bottom.color
			case topOK:
				fg, bg = top.color, theme.Space
			default:
				fg, bg = theme.Space, bottom.color
			}
			canvas.Set(x, y, '▀', Style{Fg: fg, Bg: bg})

			// Ocean-only graticule. Drawing it across land turned continents
			// into stripes at low resolution.
			if topOK && bottomOK && !top.land && !bottom.land {
				point, ok := geo.Unproject(view, nx/zoom, midNy/zoom)
				if !ok {
					continue
				}
				onGrid := nearMultiple(point.Lat, 30, tolerance) || nearMultiple(point.Lon, 30, tolerance)
				if !onGrid {
					continue
				}
				under := canvas.Get(x, y)
				fg := gridColor
				if math.Abs(point.Lat) < tolerance*0.8 || math.Abs(point.Lon) < tolerance*0.8 {
					fg = Blend(theme.GlobeGrid, theme.GlobeRim, 0.35)
				}
				canvas.Set(x, y, '·', Style{Fg: fg, Bg: under.Style.Bg})
			}
		}
	}

	// Coastline pass: a half-cell bright outline wherever a land half touches
	// water, the map edge, or the opposite half. Without this, only horizontal
	// coastlines brighten and the continents look like flat blobs.
	coastColor := Blend(theme.GlobeLandHigh, theme.GlobeRim, 0.25)
	landAt := func(mask []int8, x, y int) bool {
		if x < 0 || y < 0 || x >= width || y >= height {
			return false
		}
		return mask[y*width+x] == 2
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			index := y*width + x
			if landTop[index] == 0 && landBottom[index] == 0 {
				continue
			}
			cell := canvas.Get(x, y)
			fg, bg := cell.Style.Fg, cell.Style.Bg
			changed := false

			if landTop[index] == 2 {
				coastal := !landAt(landTop, x-1, y) || !landAt(landTop, x+1, y) ||
					landBottom[index] != 2 || !landAt(landBottom, x, y-1)
				if coastal {
					fg = Blend(fg, coastColor, 0.66)
					changed = true
				}
			}
			if landBottom[index] == 2 {
				coastal := !landAt(landBottom, x-1, y) || !landAt(landBottom, x+1, y) ||
					landTop[index] != 2 || !landAt(landTop, x, y+1)
				if coastal {
					bg = Blend(bg, coastColor, 0.66)
					changed = true
				}
			}
			if changed {
				canvas.Set(x, y, '▀', Style{Fg: fg, Bg: bg})
			}
		}
	}

	// Radar sweep on scan-capable shaders.
	if theme.Scan {
		angle := float64(frame%360) * math.Pi / 180
		length := globeRadius * 0.96
		for distance := 4.0; distance < length; distance += 1.2 {
			sx := math.Cos(angle) * distance
			sy := math.Sin(angle) * distance
			x := cx + int(sx)
			y := cy - int(sy)
			if math.Hypot(float64(x-cx), float64(y-cy)) < globeRadius {
				under := canvas.Get(x, y)
				canvas.Set(x, y, '·', Style{Fg: theme.Scanline, Bg: under.Style.Bg, Dim: true})
			}
		}
	}

	// Centre crosshair, intentionally tiny.
	if cx > 0 && cx < width && cy > 0 && cy < height {
		under := canvas.Get(cx, cy)
		canvas.Set(cx, cy, '+', Style{Fg: theme.BorderDim, Bg: under.Style.Bg})
	}

	// ---- markers ---------------------------------------------------------
	hits := make([]MarkerHit, 0, 512)
	candidates := make([]candidate, 0, 2048)
	selectedID := ""
	if selected != nil {
		selectedID = selected.ID
	}

	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		def, ok := model.LayerByID(layer.Def.ID)
		if !ok {
			def = layer.Def
		}
		entities := sampleForRender(layer.Entities, markerLimit(layer.Def.ID, zoom), selectedID)
		rank := layerRank[layer.Def.ID]
		for _, entity := range entities {
			if !shouldPlot(entity, zoom, entity.ID == selectedID) {
				continue
			}
			sx, sy, depth, visible := geo.Project(view, entity.Position())
			if !visible || depth < 0.02 {
				continue
			}
			x := cx + int(math.Round(sx*zoom*float64(radiusCols)))
			y := cy - int(math.Round(sy*zoom*float64(radiusRows)))
			if x < 1 || x >= width-1 || y < 1 || y >= height-1 {
				continue
			}
			priority := rank + entity.SeverityRank()*20
			if entity.ID == selectedID {
				priority += 10000
			}
			candidates = append(candidates, candidate{entity: entity, layer: def, x: x, y: y, priority: priority})
		}
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].priority != candidates[j].priority {
			return candidates[i].priority > candidates[j].priority
		}
		return candidates[i].entity.ID < candidates[j].entity.ID
	})

	occupied := make(map[[2]int]bool, len(candidates))
	for _, item := range candidates {
		under := canvas.Get(item.x, item.y)
		background := under.Style.Bg
		if under.R == '▀' && under.Style.Fg != "" {
			background = Blend(under.Style.Fg, under.Style.Bg, 0.5)
		}
		style := Style{
			Fg: theme.SensorColor(item.layer.Color, item.entity.SeverityRank()),
			Bg: background,
		}
		if item.entity.SeverityRank() >= 5 {
			style.Bold = true
		} else if item.entity.SeverityRank() == 4 {
			style.Bold = true
		}

		glyph := markerGlyph(item.entity, zoom, item.entity.ID == selectedID)
		pointStyle := style
		if glyph == '·' {
			pointStyle.Bold = false
		}
		key := [2]int{item.x, item.y}
		if occupied[key] && item.entity.ID != selectedID {
			// Nudge high-severity markers one cell up; drop the rest. A clean
			// globe is more useful than an overlapping pile.
			if item.entity.SeverityRank() < 4 {
				continue
			}
			key = [2]int{item.x, item.y - 1}
			if occupied[key] {
				continue
			}
			item.y--
		}

		// Keep the glyph on top of the surface colour: the marker background
		// matches the ocean so it never punches a hole in the globe.
		canvas.Set(item.x, item.y, glyph, pointStyle)
		occupied[[2]int{item.x, item.y}] = true
		hits = append(hits, MarkerHit{Entity: item.entity, X: item.x, Y: item.y, Layer: item.layer.ID})

		// Severity 5 gets a one-cell bracket so it reads even in a sea of
		// cyan aircraft.
		if item.entity.SeverityRank() >= 5 && glyph != '·' && item.entity.ID != selectedID {
			bracket := Style{Fg: theme.Bad, Bg: pointStyle.Bg, Bold: true}
			if !occupied[[2]int{item.x - 1, item.y}] {
				canvas.Set(item.x-1, item.y, '[', bracket)
			}
			if !occupied[[2]int{item.x + 1, item.y}] {
				canvas.Set(item.x+1, item.y, ']', bracket)
			}
		}
	}

	// ---- selected target -------------------------------------------------
	if selected != nil {
		sx, sy, depth, visible := geo.Project(view, selected.Position())
		if visible && depth > 0.02 {
			x := cx + int(math.Round(sx*zoom*float64(radiusCols)))
			y := cy - int(math.Round(sy*zoom*float64(radiusRows)))
			if x >= 2 && x < width-2 && y >= 2 && y < height-2 {
				lockStyle := Style{Fg: theme.Accent, Bg: theme.GlobeOceanDeep, Bold: true}
				canvas.Reticle(x, y, lockStyle, 1)
				label := selected.Label
				if label == "" {
					label = selected.ID
				}
				label = utilities.Truncate(label, 24)
				labelWidth := utilities.Width(label) + 4
				labelX := x + 4
				if labelX+labelWidth >= width-1 {
					labelX = x - labelWidth - 2
				}
				labelY := y - 3
				if labelY < 1 {
					labelY = y + 3
				}
				if labelX > 1 && labelY > 0 && labelY < height-1 {
					panelStyle := Style{Fg: theme.Accent, Bg: theme.PanelAlt}
					canvas.Fill(Rect{X: labelX, Y: labelY, W: labelWidth, H: 1}, panelStyle)
					canvas.Text(labelX+1, labelY, "▸ "+label, Style{Fg: theme.Accent, Bg: theme.PanelAlt, Bold: true})
				}
			}
		}
	}

	// HUD strip inside the globe: local coordinates, top-left.
	if width > 52 {
		hud := Style{Fg: theme.Dim, Bg: theme.Space}
		prefix := ""
		if viewFlag != "" {
			prefix = viewFlag + " · "
		}
		canvas.Fill(Rect{X: 0, Y: 0, W: width, H: 1}, Style{Bg: theme.Space})
		canvas.Text(1, 0, prefix+fmt.Sprintf("AO %s  Z%.2f", geo.FormatLatLonCompact(model.LatLon{Lat: view.Lat, Lon: view.Lon}), zoom), hud)
		canvas.TextRight(1, 0, width-2, fmt.Sprintf("LIMB %03.0f°", geo.Limb(zoom)), hud)
	}

	return hits
}

// markerGlyph selects a detailed glyph or a one-cell dot depending on zoom and
// severity. Dots keep low-priority civil traffic visible without hiding the
// landmass; arrows and diamonds are reserved for close views and alerts.
func markerGlyph(entity model.Entity, zoom float64, selected bool) rune {
	if selected {
		return detailedGlyph(entity)
	}
	severity := entity.SeverityRank()
	switch entity.Kind {
	case model.KindAircraft:
		if zoom < 1.3 && severity < 3 && entity.Meta["emergency"] == "" {
			return '·'
		}
	case model.KindSatellite:
		if zoom < 0.9 && severity < 2 {
			return '·'
		}
	case model.KindQuake:
		if zoom < 1.0 && entity.Magnitude < 5 {
			return '·'
		}
	case model.KindHazard:
		if zoom < 1.3 && severity < 4 {
			return '·'
		}
	case model.KindBase:
		if zoom < 1.4 {
			return '·'
		}
	case model.KindPort, model.KindCamera, model.KindAirport, model.KindNoGo:
		if zoom < 1.5 {
			return '·'
		}
	}
	return detailedGlyph(entity)
}

// glyphFor is the detailed glyph used by the inspector legend.
func glyphFor(entity model.Entity) rune { return detailedGlyph(entity) }

func detailedGlyph(entity model.Entity) rune {
	switch entity.Kind {
	case model.KindAircraft:
		const arrows = "▲◥▶◢▼◣◀◤"
		index := int(math.Mod(entity.Heading+22.5, 360) / 45)
		runes := []rune(arrows)
		return runes[index%len(runes)]
	case model.KindSatellite:
		return '◇'
	case model.KindQuake:
		if entity.Magnitude >= 5.5 {
			return '✶'
		}
		return '✦'
	case model.KindHazard:
		return '◆'
	case model.KindAlert:
		return '≈'
	case model.KindConflict:
		return '✕'
	case model.KindBase:
		return '⌂'
	case model.KindPort:
		return '⊔'
	case model.KindCamera:
		return '◉'
	case model.KindAirport:
		return '+'
	case model.KindNoGo:
		return '⊘'
	default:
		return '•'
	}
}

func nearMultiple(value, period, tolerance float64) bool {
	remainder := math.Mod(value+period/2, period)
	if remainder < 0 {
		remainder += period
	}
	distance := math.Abs(remainder - period/2)
	return distance < tolerance
}

// hash2D is a stable coordinate hash for stars and dithering. Do not randomise:
// the same frame must render identically in tests and snapshots.
func hash2D(x, y int) int {
	value := x*73856093 ^ y*19349663
	if value < 0 {
		value = -value
	}
	return value
}
