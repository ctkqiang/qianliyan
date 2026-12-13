package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/tui"
)

func demoStates(t *testing.T) []model.LayerState {
	t.Helper()
	return pipeline.SyncAll(context.Background(), pipeline.Config{Demo: true, Seed: 1}, nil)
}

func baseFrame(t *testing.T, states []model.LayerState) tui.FrameState {
	t.Helper()
	options := model.ConsoleOptions{
		View: model.DefaultView(), Mode: model.ModeDefault,
		Demo: true, Offline: true, NoBoot: true,
	}
	return tui.FrameState{
		Opts: options, Layers: states, View: options.View, Mode: options.Mode,
		Wire: feeds.BuildWire(states, 60), Now: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
		Started: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), Frame: 42, FPS: 10,
		InFlight: map[model.LayerID]bool{}, Demo: true, Offline: true,
		Headlines: feeds.DemoHeadlines(), NewsUpdated: time.Now().UTC(), NewsSources: 1,
	}
}

func TestRenderFrameSizes(t *testing.T) {
	states := demoStates(t)
	sizes := [][2]int{{24, 10}, {40, 15}, {60, 20}, {80, 24}, {100, 30}, {120, 40}, {160, 50}, {200, 60}}
	for _, size := range sizes {
		width, height := size[0], size[1]
		frame := tui.RenderFrame(baseFrame(t, states), width, height)
		if frame.Width() != width || frame.Height() != height {
			t.Fatalf("%dx%d canvas is %dx%d", width, height, frame.Width(), frame.Height())
		}
		lines := frame.Plain()
		if len(lines) != height {
			t.Fatalf("%dx%d plain lines = %d", width, height, len(lines))
		}
		for index, line := range lines {
			if len([]rune(line)) > width {
				t.Fatalf("%dx%d line %d exceeds width: %d > %d", width, height, index, len([]rune(line)), width)
			}
		}
		joined := strings.Join(lines, "\n")
		if !strings.Contains(joined, "QIANLIYAN") {
			t.Fatalf("%dx%d frame has no wordmark", width, height)
		}
		if !strings.Contains(joined, "DEMO") {
			t.Fatalf("%dx%d frame does not label synthetic data", width, height)
		}
	}
}

func TestRenderEveryShader(t *testing.T) {
	states := demoStates(t)
	for _, mode := range model.DisplayModes {
		state := baseFrame(t, states)
		state.Mode = mode
		frame := tui.RenderFrame(state, 120, 40)
		plain := strings.Join(frame.Plain(), "\n")
		if !strings.Contains(plain, "QIANLIYAN") {
			t.Fatalf("mode %s renders no frame", mode)
		}
		if strings.Contains(plain, "%!") {
			t.Fatalf("mode %s contains a formatting error", mode)
		}
	}
}

func TestRenderOverlays(t *testing.T) {
	states := demoStates(t)
	cases := map[string]func(*tui.FrameState){
		"help":    func(state *tui.FrameState) { state.Help = true },
		"palette": func(state *tui.FrameState) { state.PaletteActive = true; state.PaletteInput = "goto 51.5 -0.12" },
		"boot": func(state *tui.FrameState) {
			state.Boot = true
			state.InFlight = map[model.LayerID]bool{model.LayerSatellites: true}
		},
		"target": func(state *tui.FrameState) {
			entity := states[0].Entities[0]
			state.Selected = &entity
		},
		"toast":      func(state *tui.FrameState) { state.Toast = "FEED DEGRADED"; state.ToastLevel = "warn" },
		"wire-modal": func(state *tui.FrameState) { state.Focus = tui.FocusWire },
		"news":       func(state *tui.FrameState) { state.NewsOverlay = true },
	}
	for name, mutate := range cases {
		state := baseFrame(t, states)
		mutate(&state)
		frame := tui.RenderFrame(state, 100, 30)
		if lines := frame.Plain(); len(lines) != 30 {
			t.Fatalf("%s overlay produced %d lines", name, len(lines))
		}
	}
}

func TestNewsWireRendering(t *testing.T) {
	states := demoStates(t)
	state := baseFrame(t, states)
	state.NewsOverlay = true
	frame := tui.RenderFrame(state, 120, 40)
	plain := strings.Join(frame.Plain(), "\n")
	if !strings.Contains(plain, "NEWSWIRE") || !strings.Contains(plain, "DEMO WIRE") {
		t.Fatal("news overlay did not render the world wire")
	}
	if !strings.Contains(plain, "Ceasefire") {
		t.Fatal("news overlay did not render a headline")
	}
	if !strings.Contains(plain, "N  ALL") {
		t.Fatal("news footer row missing")
	}
}

func TestGlobeProducesMarkers(t *testing.T) {
	states := demoStates(t)
	canvas := tui.NewCanvas(100, 44)
	hits := tui.DrawGlobe(canvas, model.DefaultView(), tui.ThemeFor(model.ModeDefault), states, nil, 10)
	if len(hits) == 0 {
		t.Fatal("globe rendered no markers")
	}
	for _, hit := range hits {
		if hit.X < 0 || hit.X >= 100 || hit.Y < 0 || hit.Y >= 44 {
			t.Fatalf("marker outside canvas: %+v", hit)
		}
	}
}

func TestSVGIsWellFormed(t *testing.T) {
	states := demoStates(t)
	frame := tui.RenderFrame(baseFrame(t, states), 100, 30)
	svg := frame.SVG("test")
	if !strings.HasPrefix(svg, `<svg`) || !strings.HasSuffix(svg, "</svg>\n") {
		t.Fatal("SVG envelope is malformed")
	}
	if strings.Contains(svg, "%!") {
		t.Fatal("SVG contains printf error markers")
	}
	if strings.Contains(svg, `height="%`) {
		t.Fatal("SVG background rects have invalid heights")
	}
	if !strings.Contains(svg, `height="16.0"`) {
		t.Fatal("SVG background rects are missing")
	}
	if strings.Contains(svg, "<script") {
		t.Fatal("SVG must not contain script")
	}
}

func TestCanvasClipping(t *testing.T) {
	root := tui.NewCanvas(40, 20)
	sub := root.Sub(10, 5, 10, 5)
	sub.Set(-1, 0, 'X', tui.Style{Fg: "#ffffff"})
	sub.Set(10, 0, 'X', tui.Style{Fg: "#ffffff"})
	sub.Set(0, -1, 'X', tui.Style{Fg: "#ffffff"})
	sub.Set(0, 5, 'X', tui.Style{Fg: "#ffffff"})
	if root.Get(9, 5).R == 'X' || root.Get(20, 5).R == 'X' || root.Get(10, 4).R == 'X' || root.Get(10, 10).R == 'X' {
		t.Fatal("sub canvas wrote outside its parent clip")
	}
	child := sub.Sub(1, 1, 4, 2)
	child.Set(0, 0, 'X', tui.Style{Fg: "#ffffff"})
	if root.Get(11, 6).R != 'X' {
		t.Fatal("nested sub canvas did not map to root coordinates")
	}
	if root.Get(10, 6).R == 'X' {
		t.Fatal("nested sub canvas leaked left of its origin")
	}
}

func TestThemeCycle(t *testing.T) {
	mode := model.ModeDefault
	seen := map[model.DisplayMode]bool{}
	for range model.DisplayModes {
		if seen[mode] {
			t.Fatalf("cycle repeated %s", mode)
		}
		seen[mode] = true
		mode = tui.NextMode(mode)
	}
	if mode != model.ModeDefault {
		t.Fatalf("cycle ended on %s", mode)
	}
	for _, candidate := range model.DisplayModes {
		theme := tui.ThemeFor(candidate)
		if theme.BG == "" || theme.Accent == "" || theme.GlobeOcean == "" {
			t.Fatalf("theme %s is incomplete", candidate)
		}
	}
}

func TestSVGEscapesUntrustedLabels(t *testing.T) {
	canvas := tui.NewCanvas(20, 3)
	canvas.Text(0, 1, `<script>&"'`, tui.Style{Fg: "#ffffff"})
	svg := canvas.SVG("")
	if strings.Contains(svg, "<script>") {
		t.Fatal("label was not escaped")
	}
	if !strings.Contains(svg, "&lt;script&gt;") {
		t.Fatal("escaped label missing")
	}
}
