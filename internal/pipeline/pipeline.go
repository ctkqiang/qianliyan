// Package pipeline wires layer definitions to fetchers and applies results to
// runtime state. Both the TUI and the CLI use it, so `layers`, `brief` and the
// interactive console can never disagree about what "ACTIVE" or "CACHED" means.
package pipeline

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
)

// Config is the shared subset of console options that affects data loading.
type Config struct {
	Offline   bool
	Demo      bool
	Seed      int64
	CacheTTL  time.Duration
	Enabled   []model.LayerID
	EnableAll bool
}

// ConfigFromOptions adapts the TUI option struct.
func ConfigFromOptions(options model.ConsoleOptions) Config {
	return Config{
		Offline:   options.Offline,
		Demo:      options.Demo,
		Seed:      options.Seed,
		CacheTTL:  10 * time.Minute,
		Enabled:   options.Layers,
		EnableAll: false,
	}
}

// States builds the ordered runtime layer list. Layer IDs requested on the
// command line override the defaults; unknown IDs are ignored by the caller's
// validation, not silently enabled here.
func States(cfg Config) []model.LayerState {
	wanted := make(map[model.LayerID]bool, len(cfg.Enabled))
	for _, id := range cfg.Enabled {
		wanted[id] = true
	}

	defs := model.DefaultLayers()
	states := make([]model.LayerState, 0, len(defs))
	for _, def := range defs {
		enabled := def.Default
		if cfg.EnableAll {
			enabled = true
		} else if len(cfg.Enabled) > 0 {
			enabled = wanted[def.ID]
		}
		status := model.StatusStandby
		if !enabled {
			status = model.StatusDisabled
		}
		states = append(states, model.LayerState{
			Def: def, Enabled: enabled, Status: status,
			Source: def.Source,
		})
	}
	return states
}

// Fetch loads one layer according to the config. Static layers never touch the
// network; demo mode never touches cache or network.
func Fetch(ctx context.Context, cfg Config, state model.LayerState, client *http.Client) model.FeedResult {
	if cfg.Demo {
		started := time.Now()
		entities, err := feeds.Demo(state.Def.ID, cfg.Seed)
		return model.FeedResult{
			Layer: state.Def.ID, Entities: entities, Err: err,
			FetchedAt: time.Now(), Source: "DEMO (synthetic)", Elapsed: time.Since(started),
		}
	}

	fetcher, ok := feeds.ByLayer(state.Def.ID)
	if !ok {
		return model.FeedResult{Layer: state.Def.ID, Err: errUnknownLayer(state.Def.ID), FetchedAt: time.Now()}
	}
	return feeds.Sync(ctx, fetcher, client, feeds.SyncOptions{
		Offline: cfg.Offline, CacheTTL: cfg.CacheTTL,
	})
}

type unknownLayerError string

func (e unknownLayerError) Error() string    { return "unknown layer: " + string(e) }
func errUnknownLayer(id model.LayerID) error { return unknownLayerError(id) }

// Apply folds a fetch result into the matching layer state.
func Apply(states []model.LayerState, result model.FeedResult) {
	index := IndexOf(states, result.Layer)
	if index < 0 {
		return
	}
	layer := &states[index]
	layer.LastAttempt = time.Now()
	layer.Elapsed = result.Elapsed
	layer.FromCache = result.FromCache
	if result.Source != "" {
		layer.Source = result.Source
	}
	if len(result.Entities) > 0 {
		layer.Entities = result.Entities
		layer.LastSuccess = result.FetchedAt
	}

	switch {
	case result.Err == nil:
		layer.Status = model.StatusActive
		layer.LastError = ""
	case len(layer.Entities) > 0:
		layer.Status = model.StatusCached
		layer.LastError = result.Err.Error()
	default:
		layer.Status = model.StatusOffline
		layer.LastError = result.Err.Error()
	}

	if !layer.Enabled {
		layer.Status = model.StatusDisabled
	}
}

// IndexOf finds a layer by ID.
func IndexOf(states []model.LayerState, id model.LayerID) int {
	for index, state := range states {
		if state.Def.ID == id {
			return index
		}
	}
	return -1
}

// Find returns a pointer to a layer state.
func Find(states []model.LayerState, id model.LayerID) *model.LayerState {
	if index := IndexOf(states, id); index >= 0 {
		return &states[index]
	}
	return nil
}

// LoadImmediate fills everything that does not need the network: static
// catalogs, and every layer in demo mode. The TUI calls this before boot so the
// checklist starts with real counts.
func LoadImmediate(ctx context.Context, cfg Config, states []model.LayerState, client *http.Client) {
	for index := range states {
		if !states[index].Enabled {
			continue
		}
		if states[index].Def.Live && !cfg.Demo {
			continue
		}
		Apply(states, Fetch(ctx, cfg, states[index], client))
	}
}

// SyncAll resolves every enabled layer, with bounded concurrency for the live
// ones. CLI commands use it; it returns ordered, fully-populated states.
func SyncAll(ctx context.Context, cfg Config, client *http.Client) []model.LayerState {
	states := States(cfg)
	for index := range states {
		if !states[index].Enabled {
			states[index].Status = model.StatusDisabled
		}
	}
	LoadImmediate(ctx, cfg, states, client)

	semaphore := make(chan struct{}, 4)
	var waitGroup sync.WaitGroup
	for index := range states {
		state := states[index]
		if !state.Enabled || (!state.Def.Live && !cfg.Demo) || cfg.Demo {
			continue
		}
		waitGroup.Add(1)
		go func(index int) {
			defer waitGroup.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			Apply(states, Fetch(ctx, cfg, states[index], client))
		}(index)
	}
	waitGroup.Wait()
	return states
}
