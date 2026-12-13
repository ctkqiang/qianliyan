package tui

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
	"github.com/ctkqiang/qianliyan/internal/report"
	"github.com/ctkqiang/qianliyan/internal/storage"
	"github.com/ctkqiang/qianliyan/internal/utilities"
)

// App is the interactive console. It owns the event loop, the feed scheduler
// and the operator-input state; rendering remains a pure function in draw.go.
type App struct {
	opts   model.ConsoleOptions
	cfg    pipeline.Config
	client *http.Client
	ctx    context.Context

	screen *Screen
	keys   *KeyReader
	log    *storage.SessionLog

	layers []model.LayerState
	view   model.View
	mode   model.DisplayMode

	focus         Focus
	selectedLayer int
	selectedWire  int
	selected      *model.Entity
	targetCursor  int
	follow        bool

	wire     []model.Signal
	feedCh   chan model.FeedResult
	inFlight map[model.LayerID]bool
	paused   bool

	headlines    []model.Headline
	newsIndex    int
	newsCursor   int
	newsOverlay  bool
	newsInFlight bool
	newsFetched  time.Time
	newsErr      string
	newsSources  int
	newsCh       chan model.HeadlineResult
	newsTickAt   time.Time

	boot      bool
	bootStart time.Time
	bootDone  bool

	help         bool
	palette      bool
	paletteInput string

	toast      string
	toastLevel string
	toastUntil time.Time

	started  time.Time
	frame    int
	fps      int
	fpsCount int
	fpsAt    time.Time
	critical int

	lastFeedError map[model.LayerID]string
	quit          bool
	interrupted   bool
}

// New builds an App from parsed options. It performs no I/O.
func New(options model.ConsoleOptions) *App {
	if options.View.Zoom <= 0 {
		options.View = model.DefaultView()
	}
	if options.Mode == "" {
		options.Mode = model.ModeDefault
	}
	app := &App{
		opts:          options,
		cfg:           pipeline.ConfigFromOptions(options),
		client:        feeds.NewClient(),
		view:          options.View,
		mode:          options.Mode,
		focus:         FocusGlobe,
		inFlight:      map[model.LayerID]bool{},
		lastFeedError: map[model.LayerID]string{},
		feedCh:        make(chan model.FeedResult, 32),
		newsCh:        make(chan model.HeadlineResult, 4),
		newsTickAt:    time.Now(),
		boot:          !options.NoBoot,
		started:       time.Now(),
		fpsAt:         time.Now(),
	}
	app.layers = pipeline.States(app.cfg)
	if app.bootStart.IsZero() {
		app.bootStart = time.Now()
	}
	return app
}

// Layers exposes the current layer state (used by the command layer to print a
// final session summary without reaching into private fields).
func (a *App) Layers() []model.LayerState { return a.layers }

// Run opens the alternate screen and blocks until the operator quits.
func (a *App) Run(parent context.Context) (err error) {
	runContext, cancel := context.WithCancel(parent)
	defer cancel()
	a.ctx = runContext
	pipeline.LoadImmediate(a.ctx, a.cfg, a.layers, a.client)
	a.initHeadlines()

	screen, err := OpenScreen()
	if err != nil {
		return fmt.Errorf("interactive console unavailable: %w (try `qianliyan demo` or `globe --once`)", err)
	}
	a.screen = screen
	defer func() {
		if recovered := recover(); recovered != nil {
			a.closeScreen()
			panic(recovered)
		}
	}()

	a.keys = NewKeyReader()
	defer a.keys.Close()
	a.log, _ = storage.OpenSessionLog()
	if a.log != nil {
		defer a.log.Close()
		a.log.Writef("console start  mode=%s  view=%.2f/%.2f/%.2f  demo=%v offline=%v",
			a.mode, a.view.Lat, a.view.Lon, a.view.Zoom, a.opts.Demo, a.opts.Offline)
	}

	a.startInitialFetches()
	a.startNewsFetch(false)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	for !a.quit {
		select {
		case <-parent.Done():
			a.interrupted = true
			a.quit = true
		case <-signals:
			a.interrupted = true
			a.quit = true
		case result := <-a.feedCh:
			a.handleFeed(result)
		case result := <-a.newsCh:
			a.handleNews(result)
		case key, ok := <-a.keys.Events():
			if !ok {
				a.quit = true
				continue
			}
			a.handleKey(key)
		case now := <-ticker.C:
			a.tick(now)
		}
		if a.quit {
			break
		}
		a.draw()
	}

	a.closeScreen()
	a.printSummary()
	if a.log != nil {
		a.log.Writef("console end  frames=%d interrupted=%v", a.frame, a.interrupted)
	}
	if a.interrupted {
		return utilities.ErrInterrupted
	}
	return nil
}

func (a *App) initHeadlines() {
	if a.opts.Demo {
		a.headlines = feeds.DemoHeadlines()
		a.newsFetched = time.Now()
		a.newsSources = 1
		a.newsTickAt = time.Now()
		return
	}
	envelope, err := storage.ReadHeadlines()
	if err == nil && len(envelope.Items) > 0 {
		a.headlines = envelope.Items
		a.newsFetched = envelope.FetchedAt
		a.newsTickAt = time.Now()
	}
}

func (a *App) startNewsFetch(force bool) {
	if a.opts.Demo || a.newsInFlight {
		return
	}
	if !force && len(a.headlines) > 0 && !a.newsFetched.IsZero() &&
		time.Since(a.newsFetched) < 10*time.Minute {
		return
	}
	a.newsInFlight = true
	go func() {
		result := feeds.SyncHeadlines(a.ctx, a.client, a.opts.Offline, 120)
		select {
		case a.newsCh <- result:
		case <-a.ctx.Done():
		}
	}()
}

func (a *App) handleNews(result model.HeadlineResult) {
	a.newsInFlight = false
	if len(result.Items) > 0 {
		a.headlines = result.Items
		a.newsFetched = result.FetchedAt
		a.newsSources = result.Sources
		a.newsErr = ""
		a.newsIndex = 0
		a.newsTickAt = time.Now()
	}
	if result.Err != nil {
		a.newsErr = result.Err.Error()
		if len(result.Items) > 0 {
			a.setToast("NEWSWIRE: showing cached headlines", "warn")
		} else {
			a.setToast("NEWSWIRE OFFLINE — "+utilities.Truncate(result.Err.Error(), 64), "error")
		}
	}
	if a.newsCursor >= len(a.headlines) {
		a.newsCursor = maxInt(0, len(a.headlines)-1)
	}
	if a.log != nil {
		status := "ok"
		if result.Err != nil {
			status = result.Err.Error()
		}
		a.log.Writef("news items=%d sources=%d cache=%v status=%s", len(result.Items), result.Sources, result.FromCache, status)
	}
}

func (a *App) startInitialFetches() {
	if a.opts.Demo {
		return
	}
	for _, def := range model.DefaultLayers() {
		index := pipeline.IndexOf(a.layers, def.ID)
		if index < 0 || !a.layers[index].Enabled {
			continue
		}
		if !def.Live {
			continue
		}
		a.startFetch(def.ID)
	}
}

func (a *App) startFetch(id model.LayerID) {
	if a.opts.Demo {
		return
	}
	if a.inFlight[id] {
		return
	}
	index := pipeline.IndexOf(a.layers, id)
	if index < 0 || !a.layers[index].Enabled {
		return
	}
	a.inFlight[id] = true
	if a.layers[index].Status != model.StatusActive {
		a.layers[index].Status = model.StatusAcquiring
	}
	state := a.layers[index]
	go func() {
		fetchCtx, cancel := context.WithTimeout(a.ctx, 60*time.Second)
		defer cancel()
		result := pipeline.Fetch(fetchCtx, a.cfg, state, a.client)
		select {
		case a.feedCh <- result:
		case <-a.ctx.Done():
		}
	}()
}

func (a *App) handleFeed(result model.FeedResult) {
	delete(a.inFlight, result.Layer)
	before := countCritical(a.layers)
	pipeline.Apply(a.layers, result)
	after := countCritical(a.layers)
	if a.opts.Bell && after > before && a.screen != nil {
		a.screen.Bell()
	}
	a.critical = after

	if a.log != nil {
		status := "ok"
		if result.Err != nil {
			status = result.Err.Error()
		}
		a.log.Writef("feed layer=%s count=%d cache=%v elapsed=%s status=%s",
			result.Layer, len(result.Entities), result.FromCache,
			utilities.FormatDuration(result.Elapsed), status)
	}

	if result.Err != nil {
		index := pipeline.IndexOf(a.layers, result.Layer)
		status := "err"
		if index >= 0 && len(a.layers[index].Entities) > 0 {
			status = "cached"
		}
		message := result.Err.Error()
		if a.lastFeedError[result.Layer] != message {
			a.lastFeedError[result.Layer] = message
			if status == "cached" {
				a.setToast(fmt.Sprintf("%s: cached payload (%s)", strings.ToUpper(string(result.Layer)), utilities.FormatAge(time.Since(result.FetchedAt))), "warn")
			} else {
				a.setToast(fmt.Sprintf("%s: OFFLINE — %s", strings.ToUpper(string(result.Layer)), utilities.Truncate(message, 70)), "error")
			}
		}
	} else {
		delete(a.lastFeedError, result.Layer)
	}

	a.rebuildWire()
	a.reselect()
	a.maybeFinishBoot()
}

func countCritical(layers []model.LayerState) int {
	count := 0
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			if entity.SeverityRank() >= 5 {
				count++
			}
		}
	}
	return count
}

func (a *App) reselect() {
	if a.selected == nil {
		return
	}
	for _, layer := range a.layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			if entity.ID == a.selected.ID {
				copy := entity
				a.selected = &copy
				return
			}
		}
	}
	a.selected = nil
	a.follow = false
}

func (a *App) rebuildWire() {
	a.wire = feeds.BuildWire(a.layers, 60)
	if a.selectedWire >= len(a.wire) {
		a.selectedWire = maxInt(0, len(a.wire)-1)
	}
}

func (a *App) tick(now time.Time) {
	a.frame++
	a.fpsCount++
	if now.Sub(a.fpsAt) >= time.Second {
		a.fps = a.fpsCount
		a.fpsCount = 0
		a.fpsAt = now
	}

	if a.follow && a.selected != nil {
		a.view.Lat = a.selected.Lat
		a.view.Lon = a.selected.Lon
	} else if a.view.AutoRotate && !a.paused {
		a.view.Lon = geo.NormalizeLon(a.view.Lon + 0.15)
	}

	if len(a.headlines) > 0 && now.Sub(a.newsTickAt) >= 5*time.Second {
		a.newsIndex = (a.newsIndex + 1) % len(a.headlines)
		a.newsTickAt = now
	}
	if !a.newsInFlight && !a.opts.Demo && (a.newsFetched.IsZero() || now.Sub(a.newsFetched) >= 10*time.Minute) {
		a.startNewsFetch(false)
	}

	if a.boot {
		a.maybeFinishBoot()
	}
	if a.toast != "" && now.After(a.toastUntil) {
		a.toast = ""
	}

	if !a.paused && !a.opts.Demo {
		for _, def := range model.DefaultLayers() {
			if !def.Live {
				continue
			}
			index := pipeline.IndexOf(a.layers, def.ID)
			if index < 0 || !a.layers[index].Enabled || a.inFlight[def.ID] {
				continue
			}
			last := a.layers[index].LastAttempt
			interval := def.Interval
			if a.opts.Refresh > 0 {
				interval = a.opts.Refresh
			}
			if interval < 5*time.Second {
				interval = 5 * time.Second
			}
			if last.IsZero() || now.Sub(last) >= interval {
				a.startFetch(def.ID)
			}
		}
	}

	if a.opts.Duration > 0 && time.Since(a.started) >= a.opts.Duration {
		a.quit = true
	}
}

func (a *App) maybeFinishBoot() {
	if !a.boot {
		return
	}
	elapsed := time.Since(a.bootStart)
	if elapsed < 1200*time.Millisecond {
		return
	}
	for _, def := range model.DefaultLayers() {
		if def.Live && a.inFlight[def.ID] {
			if elapsed < 5*time.Second {
				return
			}
		}
	}
	a.boot = false
	a.bootDone = true
	a.setToast("SENSOR FUSION ONLINE · ALL STATIONS REPORTING", "good")
}

func (a *App) draw() {
	if a.screen == nil {
		return
	}
	a.screen.Resize()
	width, height := a.screen.Size()
	if width < 10 || height < 6 {
		return
	}
	canvas := RenderFrame(a.frameState(), width, height)
	_ = a.screen.Draw(canvas)
}

func (a *App) frameState() FrameState {
	return FrameState{
		Opts:          a.opts,
		Layers:        a.layers,
		View:          a.view,
		Mode:          a.mode,
		Selected:      a.selected,
		Wire:          a.wire,
		Focus:         a.focus,
		SelectedLayer: a.selectedLayer,
		SelectedWire:  a.selectedWire,
		Now:           time.Now().UTC(),
		Started:       a.started,
		Frame:         a.frame,
		FPS:           a.fps,
		InFlight:      a.inFlight,
		Toast:         a.toast,
		ToastLevel:    a.toastLevel,
		Help:          a.help,
		PaletteActive: a.palette,
		PaletteInput:  a.paletteInput,
		Boot:          a.boot,
		BootElapsed:   time.Since(a.bootStart),
		Offline:       a.opts.Offline,
		Demo:          a.opts.Demo,
		Paused:        a.paused,
		LogPath:       a.logPath(),
		Headlines:     a.headlines,
		NewsIndex:     a.newsIndex,
		NewsOverlay:   a.newsOverlay,
		NewsCursor:    a.newsCursor,
		NewsInFlight:  a.newsInFlight,
		NewsError:     a.newsErr,
		NewsUpdated:   a.newsFetched,
		NewsSources:   a.newsSources,
	}
}

func (a *App) logPath() string {
	if a.log == nil {
		return ""
	}
	return a.log.Path()
}

func (a *App) setToast(message, level string) {
	a.toast = message
	a.toastLevel = level
	a.toastUntil = time.Now().Add(4 * time.Second)
}

func (a *App) handleKey(key Key) {
	if key.Ctrl && (key.Rune == 'c' || key.Rune == 'd') {
		a.interrupted = true
		a.quit = true
		return
	}

	if a.boot {
		if key.Name == "esc" || key.Name == "enter" || key.Rune == ' ' || key.Rune == 'q' {
			if key.Rune == 'q' && key.Name == "" {
				// q during boot skips rather than quits: a stray keystroke
				// should not kill an acquisition in progress.
				a.boot = false
				return
			}
			a.boot = false
			a.bootDone = true
		}
		return
	}

	if a.palette {
		a.handlePaletteKey(key)
		return
	}

	if a.help {
		switch {
		case key.Name == "esc", key.Rune == '?', key.Name == "f1":
			a.help = false
		case key.Rune == 'q':
			a.quit = true
		}
		return
	}

	if a.newsOverlay {
		a.handleNewsKey(key)
		return
	}

	switch key.Name {
	case "tab":
		if key.Shift {
			a.focus = (a.focus + 2) % 3
		} else {
			a.focus = (a.focus + 1) % 3
		}
		return
	case "esc":
		if a.focus != FocusGlobe {
			a.focus = FocusGlobe
		} else if a.selected != nil {
			a.selected = nil
			a.follow = false
			a.setToast("TARGET RELEASED", "warn")
		}
		return
	case "f1":
		a.help = true
		return
	case "up":
		a.handleUp(key.Shift)
		return
	case "down":
		a.handleDown(key.Shift)
		return
	case "left":
		if a.focus == FocusGlobe {
			a.pan(-4, 0)
		}
		return
	case "right":
		if a.focus == FocusGlobe {
			a.pan(4, 0)
		}
		return
	case "home":
		a.view = model.DefaultView()
		a.view.AutoRotate = false
		return
	case "end":
		a.view.Zoom = 1
		return
	case "pgup":
		if a.focus == FocusWire {
			a.selectedWire = maxInt(0, a.selectedWire-5)
		}
		return
	case "pgdown":
		if a.focus == FocusWire {
			a.selectedWire = minInt(maxInt(0, len(a.wire)-1), a.selectedWire+5)
		}
		return
	case "enter":
		if a.focus == FocusLayers {
			a.lockLayerTarget()
		} else if a.focus == FocusWire {
			a.lockWireTarget()
		} else {
			a.nextTarget(1)
		}
		return
	case "space":
		if a.focus == FocusLayers {
			a.toggleLayer(a.selectedLayer)
		} else {
			a.view.AutoRotate = !a.view.AutoRotate
			a.follow = false
			a.setToast(fmt.Sprintf("AUTO-ORBIT %s", onOff(a.view.AutoRotate)), "info")
		}
		return
	case "backspace":
		a.focus = FocusGlobe
		return
	}

	switch key.Rune {
	case 'q', 'Q':
		a.quit = true
	case ' ':
		if a.focus == FocusLayers {
			a.toggleLayer(a.selectedLayer)
		} else {
			a.view.AutoRotate = !a.view.AutoRotate
			a.follow = false
			a.setToast(fmt.Sprintf("AUTO-ORBIT %s", onOff(a.view.AutoRotate)), "info")
		}
	case '?':
		a.help = true
	case 'l', 'L':
		a.focus = FocusLayers
	case 'w', 'W':
		a.focus = FocusWire
	case 'v', 'V':
		a.mode = NextMode(a.mode)
		theme := ThemeFor(a.mode)
		a.setToast("SHADER "+theme.Label+" · "+theme.Tagline, "good")
		if a.log != nil {
			a.log.Writef("shader mode=%s", a.mode)
		}
	case 'r':
		a.refreshSelected()
	case 'R':
		a.refreshAll()
	case 'p', 'P':
		a.paused = !a.paused
		a.setToast("FEED REFRESH "+strings.ToUpper(onOff(!a.paused)), "warn")
	case 't':
		a.nextTarget(1)
	case 'T':
		a.nextTarget(-1)
	case 'f', 'F':
		if a.selected == nil {
			a.nextTarget(1)
		}
		a.follow = !a.follow
		if a.follow {
			a.focus = FocusGlobe
			a.setToast("FOLLOWING "+a.selected.Label, "info")
		} else {
			a.setToast("FOLLOW DISENGAGED", "warn")
		}
	case 'c', 'C':
		a.centreHottest()
	case 'n', 'N':
		a.newsOverlay = true
		a.newsIndex = clampIndex(a.newsIndex, len(a.headlines))
		a.newsCursor = clampIndex(a.newsCursor, len(a.headlines))
		if len(a.headlines) == 0 {
			a.startNewsFetch(true)
		}
	case 'g', 'G':
		a.openPalette("goto ")
	case '/', ':':
		a.openPalette("")
	case 's', 'S':
		a.snapshot()
	case 'e', 'E':
		a.exportBrief()
	case 'o', 'O':
		a.openSelectedURL()
	case 'b', 'B':
		a.boot = true
		a.bootStart = time.Now()
		a.bootDone = false
	case '0':
		a.view = model.DefaultView()
		a.view.AutoRotate = false
		a.setToast("VIEW RESET // AO 24.0N 45.0E", "info")
	case '+', '=':
		a.zoom(0.15)
	case '-', '_':
		a.zoom(-0.15)
	default:
		if key.Rune >= '1' && key.Rune <= '9' {
			index := int(key.Rune - '1')
			a.toggleLayer(index)
		}
	}
}

func (a *App) handleNewsKey(key Key) {
	switch key.Name {
	case "esc":
		a.newsOverlay = false
	case "up":
		a.newsCursor = maxInt(0, a.newsCursor-1)
	case "down":
		a.newsCursor = minInt(maxInt(0, len(a.headlines)-1), a.newsCursor+1)
	case "pgup":
		a.newsCursor = maxInt(0, a.newsCursor-8)
	case "pgdown":
		a.newsCursor = minInt(maxInt(0, len(a.headlines)-1), a.newsCursor+8)
	case "enter":
		a.openHeadline()
	case "tab":
		a.newsOverlay = false
	default:
		switch key.Rune {
		case 'n', 'N', 'q':
			if key.Rune == 'q' {
				a.quit = true
				return
			}
			a.newsOverlay = false
		case 'o', 'O':
			a.openHeadline()
		case 'r', 'R':
			a.startNewsFetch(true)
			a.setToast("NEWSWIRE REFRESH …", "info")
		case '?':
			a.newsOverlay = false
			a.help = true
		}
	}
}

func (a *App) openHeadline() {
	if len(a.headlines) == 0 {
		a.setToast("NO HEADLINES TO OPEN", "warn")
		return
	}
	index := clampIndex(a.newsCursor, len(a.headlines))
	if a.headlines[index].URL == "" {
		a.setToast("DEMO HEADLINE — NO EXTERNAL URL", "warn")
		return
	}
	if err := utilities.OpenURL(a.headlines[index].URL); err != nil {
		a.setToast("OPEN FAILED: "+err.Error(), "error")
		return
	}
	a.setToast("HEADLINE OPENED IN BROWSER", "good")
}

func (a *App) handleUp(shift bool) {
	switch a.focus {
	case FocusLayers:
		a.selectedLayer = maxInt(0, a.selectedLayer-1)
	case FocusWire:
		a.selectedWire = maxInt(0, a.selectedWire-1)
	default:
		step := 2.0
		if shift {
			step = 0.5
		}
		a.pan(0, step)
	}
}

func (a *App) handleDown(shift bool) {
	switch a.focus {
	case FocusLayers:
		a.selectedLayer = minInt(len(a.layers)-1, a.selectedLayer+1)
	case FocusWire:
		a.selectedWire = minInt(maxInt(0, len(a.wire)-1), a.selectedWire+1)
	default:
		step := 2.0
		if shift {
			step = 0.5
		}
		a.pan(0, -step)
	}
}

func (a *App) pan(dLon, dLat float64) {
	a.view.Lon = geo.NormalizeLon(a.view.Lon + dLon)
	a.view.Lat = geo.Clamp(a.view.Lat+dLat, -85, 85)
	a.view.AutoRotate = false
	a.follow = false
}

func (a *App) zoom(delta float64) {
	a.view.Zoom = geo.Clamp(a.view.Zoom+delta, 0.7, 4)
	a.setToast(fmt.Sprintf("ZOOM %.2f · LIMB %.0f°", a.view.Zoom, geo.Limb(a.view.Zoom)), "info")
}

func (a *App) toggleLayer(index int) {
	if index < 0 || index >= len(a.layers) {
		return
	}
	layer := &a.layers[index]
	layer.Enabled = !layer.Enabled
	if layer.Enabled {
		layer.Status = model.StatusStandby
		a.selectedLayer = index
		a.startFetch(layer.Def.ID)
	} else {
		layer.Status = model.StatusDisabled
		if a.selected != nil && a.selected.Layer == layer.Def.ID {
			a.selected = nil
			a.follow = false
		}
	}
	a.rebuildWire()
	a.setToast(fmt.Sprintf("%s %s", layer.Def.Label, strings.ToUpper(onOff(layer.Enabled))), "info")
	if a.log != nil {
		a.log.Writef("layer toggle id=%s enabled=%v", layer.Def.ID, layer.Enabled)
	}
}

func (a *App) refreshSelected() {
	if a.selectedLayer < 0 || a.selectedLayer >= len(a.layers) {
		return
	}
	layer := a.layers[a.selectedLayer]
	if !layer.Enabled {
		a.setToast("LAYER DISABLED", "warn")
		return
	}
	if !layer.Def.Live || a.opts.Demo {
		result := pipeline.Fetch(a.ctx, a.cfg, layer, a.client)
		a.handleFeed(result)
		a.setToast(strings.ToUpper(string(layer.Def.ID))+" RELOADED", "good")
		return
	}
	a.startFetch(layer.Def.ID)
	a.setToast("SYNC "+strings.ToUpper(string(layer.Def.ID))+" …", "info")
}

func (a *App) refreshAll() {
	a.setToast("SYNCING ALL SENSORS …", "info")
	for _, def := range model.DefaultLayers() {
		index := pipeline.IndexOf(a.layers, def.ID)
		if index < 0 || !a.layers[index].Enabled {
			continue
		}
		if def.Live && !a.opts.Demo {
			a.startFetch(def.ID)
		}
	}
	a.rebuildWire()
}

func (a *App) lockLayerTarget() {
	if a.selectedLayer < 0 || a.selectedLayer >= len(a.layers) {
		return
	}
	layer := a.layers[a.selectedLayer]
	if len(layer.Entities) == 0 {
		a.setToast("NO TRACKS ON "+strings.ToUpper(string(layer.Def.ID)), "warn")
		return
	}
	best := layer.Entities[0]
	for _, entity := range layer.Entities[1:] {
		if entity.SeverityRank() > best.SeverityRank() {
			best = entity
		}
	}
	a.selectEntity(best)
}

func (a *App) lockWireTarget() {
	if a.selectedWire < 0 || a.selectedWire >= len(a.wire) {
		return
	}
	signal := a.wire[a.selectedWire]
	for _, layer := range a.layers {
		for _, entity := range layer.Entities {
			if entity.ID == signal.EntityID {
				a.selectEntity(entity)
				return
			}
		}
	}
	a.setToast("SIGNAL NO LONGER ON GLOBE", "warn")
}

func (a *App) selectEntity(entity model.Entity) {
	copy := entity
	a.selected = &copy
	a.follow = false
	if index := pipeline.IndexOf(a.layers, entity.Layer); index >= 0 {
		a.selectedLayer = index
	}
	a.setToast("TARGET LOCKED · "+utilities.Truncate(entity.Label, 40), "good")
	if a.log != nil {
		a.log.Writef("target lock id=%s label=%s lat=%.4f lon=%.4f", entity.ID, entity.Label, entity.Lat, entity.Lon)
	}
}

func (a *App) nextTarget(direction int) {
	targets := a.targetables()
	if len(targets) == 0 {
		a.setToast("NO TARGETS IN CURRENT PICTURE", "warn")
		return
	}
	cursor := -1
	if a.selected != nil {
		for index, entity := range targets {
			if entity.ID == a.selected.ID {
				cursor = index
				break
			}
		}
	}
	if cursor == -1 {
		if direction >= 0 {
			cursor = 0
		} else {
			cursor = len(targets) - 1
		}
	} else {
		cursor = (cursor + direction + len(targets)) % len(targets)
	}
	a.targetCursor = cursor
	a.selectEntity(targets[cursor])
}

func (a *App) targetables() []model.Entity {
	list := make([]model.Entity, 0, 2048)
	for _, layer := range a.layers {
		if !layer.Enabled {
			continue
		}
		list = append(list, layer.Entities...)
	}
	centre := model.LatLon{Lat: a.view.Lat, Lon: a.view.Lon}
	sort.SliceStable(list, func(i, j int) bool {
		si, sj := list[i].SeverityRank(), list[j].SeverityRank()
		if si != sj {
			return si > sj
		}
		di := geo.DistanceKM(centre, list[i].Position())
		dj := geo.DistanceKM(centre, list[j].Position())
		if math.Abs(di-dj) > 2 {
			return di < dj
		}
		return list[i].Label < list[j].Label
	})
	return list
}

func (a *App) centreHottest() {
	if a.selected != nil {
		a.view.Lat = a.selected.Lat
		a.view.Lon = a.selected.Lon
		a.view.AutoRotate = false
		a.follow = true
		a.setToast("CENTRED ON "+a.selected.Label, "info")
		return
	}
	if len(a.wire) == 0 {
		a.setToast("NO ACTIVE SIGNALS TO CENTRE", "warn")
		return
	}
	signal := a.wire[0]
	for _, layer := range a.layers {
		for _, entity := range layer.Entities {
			if entity.ID == signal.EntityID {
				a.selectEntity(entity)
				a.view.Lat = entity.Lat
				a.view.Lon = entity.Lon
				a.view.AutoRotate = false
				a.follow = true
				return
			}
		}
	}
	a.setToast("SIGNAL NOT LOCATED", "warn")
}

func (a *App) openSelectedURL() {
	if a.selected == nil {
		a.setToast("NO TARGET LOCKED", "warn")
		return
	}
	if a.selected.URL == "" {
		a.setToast("TARGET HAS NO EXTERNAL FEED", "warn")
		return
	}
	if err := utilities.OpenURL(a.selected.URL); err != nil {
		a.setToast("OPEN FAILED: "+err.Error(), "error")
		return
	}
	a.setToast("FEED OPENED IN BROWSER", "good")
}

func (a *App) openPalette(prefix string) {
	a.palette = true
	a.paletteInput = prefix
	a.focus = FocusGlobe
}

func (a *App) handlePaletteKey(key Key) {
	switch key.Name {
	case "esc":
		a.palette = false
		a.paletteInput = ""
	case "enter":
		input := strings.TrimSpace(a.paletteInput)
		a.palette = false
		a.paletteInput = ""
		if input != "" {
			if err := a.execute(input); err != nil {
				a.setToast("COMMAND ERROR: "+err.Error(), "error")
			}
		}
	case "backspace":
		runes := []rune(a.paletteInput)
		if len(runes) > 0 {
			a.paletteInput = string(runes[:len(runes)-1])
		}
	case "tab":
		a.completePalette()
	default:
		if key.Rune >= 32 && key.Rune != 127 {
			a.paletteInput += string(key.Rune)
		}
	}
}

func (a *App) completePalette() {
	input := a.paletteInput
	fields := strings.Fields(input)
	commands := []string{"goto", "zoom", "layer", "mode", "target", "follow", "refresh", "export", "snapshot", "news", "open", "pause", "resume", "help", "quit"}

	if len(fields) == 0 {
		a.paletteInput = "goto "
		return
	}
	if len(fields) == 1 && !strings.HasSuffix(input, " ") {
		prefix := strings.ToLower(fields[0])
		matches := make([]string, 0, 4)
		for _, command := range commands {
			if strings.HasPrefix(command, prefix) {
				matches = append(matches, command)
			}
		}
		if len(matches) == 1 {
			a.paletteInput = matches[0] + " "
		}
		return
	}

	command := strings.ToLower(fields[0])
	last := fields[len(fields)-1]
	switch command {
	case "layer":
		if len(fields) == 2 {
			for _, def := range model.DefaultLayers() {
				if strings.HasPrefix(strings.ToLower(string(def.ID)), strings.ToLower(last)) {
					a.paletteInput = "layer " + string(def.ID) + " "
					return
				}
			}
		}
	case "mode", "theme":
		for _, mode := range model.DisplayModes {
			if strings.HasPrefix(strings.ToLower(string(mode)), strings.ToLower(last)) {
				a.paletteInput = "mode " + strings.ToLower(string(mode))
				return
			}
		}
	}
}

func (a *App) execute(input string) error {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		return nil
	}
	if a.log != nil {
		a.log.Writef("palette command=%q", input)
	}

	switch strings.ToLower(fields[0]) {
	case "goto":
		rest := strings.NewReplacer(",", " ", "/", " ").Replace(strings.Join(fields[1:], " "))
		parts := strings.Fields(rest)
		if len(parts) < 2 {
			return fmt.Errorf("goto needs <lat> <lon>")
		}
		lat, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			return fmt.Errorf("latitude: %v", err)
		}
		lon, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			return fmt.Errorf("longitude: %v", err)
		}
		if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			return fmt.Errorf("coordinates out of range")
		}
		a.view.Lat, a.view.Lon = lat, lon
		a.view.AutoRotate = false
		a.follow = false
		a.focus = FocusGlobe
		a.setToast(fmt.Sprintf("SLew TO %s", geo.FormatLatLon(model.LatLon{Lat: lat, Lon: lon})), "info")
		return nil

	case "zoom":
		if len(fields) < 2 {
			return fmt.Errorf("zoom needs a level")
		}
		level, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			return fmt.Errorf("zoom: %v", err)
		}
		a.view.Zoom = geo.Clamp(level, 0.7, 4)
		a.setToast(fmt.Sprintf("ZOOM %.2f", a.view.Zoom), "info")
		return nil

	case "layer":
		if len(fields) < 2 {
			return fmt.Errorf("layer needs an id")
		}
		index := a.findLayer(fields[1])
		if index < 0 {
			return fmt.Errorf("unknown layer %q", fields[1])
		}
		action := "toggle"
		if len(fields) >= 3 {
			action = strings.ToLower(fields[2])
		}
		enabled := a.layers[index].Enabled
		switch action {
		case "on", "enable":
			if !enabled {
				a.toggleLayer(index)
			}
		case "off", "disable":
			if enabled {
				a.toggleLayer(index)
			}
		case "toggle", "":
			a.toggleLayer(index)
		default:
			return fmt.Errorf("layer action must be on/off/toggle")
		}
		return nil

	case "mode", "theme":
		if len(fields) < 2 {
			return fmt.Errorf("mode needs a name")
		}
		mode, err := parseMode(fields[1])
		if err != nil {
			return err
		}
		a.mode = mode
		a.setToast("SHADER "+ThemeFor(mode).Label, "good")
		return nil

	case "target":
		if len(fields) < 2 {
			return fmt.Errorf("target needs a query")
		}
		query := strings.ToLower(strings.Join(fields[1:], " "))
		for _, entity := range a.targetables() {
			if strings.Contains(strings.ToLower(entity.Label), query) || strings.Contains(strings.ToLower(entity.ID), query) {
				a.selectEntity(entity)
				return nil
			}
		}
		return fmt.Errorf("no target matching %q", query)

	case "follow":
		if len(fields) == 1 {
			a.follow = !a.follow
			return nil
		}
		switch strings.ToLower(fields[1]) {
		case "on":
			if a.selected == nil {
				a.nextTarget(1)
			}
			a.follow = a.selected != nil
		case "off":
			a.follow = false
		default:
			query := strings.ToLower(strings.Join(fields[1:], " "))
			for _, entity := range a.targetables() {
				if strings.Contains(strings.ToLower(entity.Label), query) {
					a.selectEntity(entity)
					a.follow = true
					return nil
				}
			}
			return fmt.Errorf("no target matching %q", query)
		}
		return nil

	case "refresh", "sync":
		if len(fields) == 1 || strings.EqualFold(fields[1], "all") {
			a.refreshAll()
			return nil
		}
		index := a.findLayer(fields[1])
		if index < 0 {
			return fmt.Errorf("unknown layer %q", fields[1])
		}
		a.selectedLayer = index
		a.refreshSelected()
		return nil

	case "export", "brief":
		path := "auto"
		if len(fields) > 1 {
			path = strings.Join(fields[1:], " ")
		}
		return a.export(path)

	case "snapshot":
		path := ""
		if len(fields) > 1 {
			path = strings.Join(fields[1:], " ")
		}
		return a.snapshotTo(path)

	case "open":
		a.openSelectedURL()
		return nil

	case "pause":
		a.paused = true
		return nil
	case "resume":
		a.paused = false
		return nil
	case "news", "wire":
		a.newsOverlay = true
		if len(a.headlines) == 0 {
			a.startNewsFetch(true)
		}
		return nil
	case "layers":
		active, healthy := 0, 0
		for _, layer := range a.layers {
			if layer.Enabled {
				active++
			}
			if layer.Healthy() {
				healthy++
			}
		}
		a.setToast(fmt.Sprintf("%d/%d SENSORS ENABLED · %d HEALTHY", active, len(a.layers), healthy), "info")
		return nil
	case "help":
		a.help = true
		return nil
	case "quit", "exit", "abort":
		a.quit = true
		return nil
	default:
		return fmt.Errorf("unknown command %q", fields[0])
	}
}

func (a *App) findLayer(query string) int {
	query = strings.ToLower(strings.TrimSpace(query))
	for index, layer := range a.layers {
		def := layer.Def
		candidates := []string{
			strings.ToLower(string(def.ID)),
			strings.ToLower(def.Short),
			strings.ToLower(def.Label),
			strings.ReplaceAll(strings.ToLower(def.Label), " ", ""),
		}
		for _, candidate := range candidates {
			if candidate == query || strings.HasPrefix(candidate, query) {
				return index
			}
		}
	}
	return -1
}

func parseMode(value string) (model.DisplayMode, error) {
	value = strings.ToUpper(strings.TrimSpace(value))
	switch value {
	case "DEFAULT", "COMBAT", "NORMAL":
		return model.ModeDefault, nil
	case "NVG", "NIGHT":
		return model.ModeNVG, nil
	case "FLIR", "IR":
		return model.ModeFLIR, nil
	case "CRT", "PHOSPHOR":
		return model.ModeCRT, nil
	case "GOD", "OVERDRIVE":
		return model.ModeGOD, nil
	case "SURV", "SURVEILLANCE":
		return model.ModeSurv, nil
	}
	return "", fmt.Errorf("mode must be combat/nvg/flir/crt/god/surv")
}

func (a *App) snapshot() {
	if err := a.snapshotTo(""); err != nil {
		a.setToast("SNAPSHOT FAILED: "+err.Error(), "error")
		return
	}
}

func (a *App) snapshotTo(path string) error {
	if _, err := storage.EnsureRuntimeDirs(); err != nil {
		return err
	}
	width, height := 120, 40
	if a.screen != nil {
		width, height = a.screen.Size()
	}
	state := a.frameState()
	state.Help = false
	state.PaletteActive = false
	state.Boot = false
	state.Toast = ""
	canvas := RenderFrame(state, width, height)
	resolved, _ := storage.SnapshotPath(path)
	svg := canvas.SVG("QIANLIYAN // 千里眼 · " + time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(resolved, []byte(svg), constants.FILE_PERMISSION); err != nil {
		return err
	}
	a.setToast("SNAPSHOT · "+resolved, "good")
	if a.log != nil {
		a.log.Writef("snapshot path=%s", resolved)
	}
	return nil
}

func (a *App) exportBrief() {
	if err := a.export("auto"); err != nil {
		a.setToast("EXPORT FAILED: "+err.Error(), "error")
	}
}

func (a *App) export(path string) error {
	brief := report.Brief{
		Generated: time.Now().UTC(),
		Version:   constants.EffectiveVersion(),
		View:      a.view,
		Mode:      a.mode,
		Offline:   a.opts.Offline,
		Demo:      a.opts.Demo,
		Layers:    a.layers,
		Signals:   a.wire,
		Headlines: a.headlines,
		Selected:  a.selected,
	}
	resolved, err := report.Write(path, brief)
	if err != nil {
		return err
	}
	a.setToast("BRIEF EXPORTED · "+resolved, "good")
	if a.log != nil {
		a.log.Writef("brief path=%s", resolved)
	}
	return nil
}

func (a *App) closeScreen() {
	if a.screen != nil {
		a.screen.Close()
		a.screen = nil
	}
}

func (a *App) printSummary() {
	duration := time.Since(a.started)
	tracks := 0
	healthy := 0
	for _, layer := range a.layers {
		tracks += layer.Count()
		if layer.Healthy() {
			healthy++
		}
	}

	utilities.Blank()
	utilities.Success("CONSOLE OFFLINE · %s secured", strings.ToUpper(constants.DISPLAY))
	pairs := []utilities.KeyValue{
		{Key: "Session", Value: utilities.FormatDuration(duration)},
		{Key: "Frames", Value: utilities.HumanInt(a.frame)},
		{Key: "Sensors", Value: fmt.Sprintf("%d/%d healthy", healthy, len(a.layers))},
		{Key: "Tracks", Value: utilities.HumanInt(tracks)},
	}
	if a.log != nil {
		pairs = append(pairs, utilities.KeyValue{Key: "Flight log", Value: a.log.Path()})
	}
	utilities.KeyValues(pairs)
}

func onOff(value bool) string {
	if value {
		return "on"
	}
	return "off"
}
