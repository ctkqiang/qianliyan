package tests

import (
	"context"
	"testing"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/network/feeds"
	"github.com/ctkqiang/qianliyan/internal/pipeline"
)

func TestDemoEveryLayerHasTracks(t *testing.T) {
	for _, def := range model.DefaultLayers() {
		entities, err := feeds.Demo(def.ID, 7)
		if err != nil {
			t.Fatalf("%s demo: %v", def.ID, err)
		}
		if len(entities) == 0 {
			t.Fatalf("%s demo returned no tracks", def.ID)
		}
		seen := map[string]bool{}
		for _, entity := range entities {
			if entity.Layer != def.ID {
				t.Fatalf("%s entity has layer %s", def.ID, entity.Layer)
			}
			if entity.ID == "" || seen[entity.ID] {
				t.Fatalf("%s has an empty or duplicate ID: %q", def.ID, entity.ID)
			}
			seen[entity.ID] = true
			point := entity.Position()
			if !point.Valid() {
				t.Fatalf("%s invalid coordinates: %+v", def.ID, point)
			}
			if entity.Kind == "" {
				t.Fatalf("%s entity missing kind: %+v", def.ID, entity)
			}
		}
	}
}

func TestDemoIsDeterministic(t *testing.T) {
	first, err := feeds.Demo(model.LayerAircraft, 42)
	if err != nil {
		t.Fatal(err)
	}
	second, err := feeds.Demo(model.LayerAircraft, 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) {
		t.Fatalf("lengths differ: %d vs %d", len(first), len(second))
	}
	for index := range first {
		if first[index].Label != second[index].Label || first[index].Lat != second[index].Lat {
			t.Fatalf("seed 42 is not deterministic at %d", index)
		}
	}
}

func TestStaticSyncNeedsNoNetwork(t *testing.T) {
	// A nil client would panic inside a network fetch; static layers must not
	// touch it.
	fetcher, ok := feeds.ByLayer(model.LayerBases)
	if !ok {
		t.Fatal("bases fetcher missing")
	}
	result := feeds.Sync(context.Background(), fetcher, nil, feeds.SyncOptions{})
	if result.Err != nil {
		t.Fatalf("static sync: %v", result.Err)
	}
	if len(result.Entities) < 50 {
		t.Fatalf("static sync returned %d bases", len(result.Entities))
	}
}

func TestBuildWireSortedAndFiltered(t *testing.T) {
	states := pipeline.SyncAll(context.Background(), pipeline.Config{Demo: true, Seed: 3, EnableAll: true}, nil)
	wire := feeds.BuildWire(states, 60)
	if len(wire) == 0 {
		t.Fatal("wire is empty for an all-layer demo")
	}
	previous := 6
	for _, signal := range wire {
		if signal.Severity < 3 {
			t.Fatalf("wire includes severity %d", signal.Severity)
		}
		if signal.Severity > previous {
			t.Fatalf("wire is not sorted by severity: %d after %d", signal.Severity, previous)
		}
		previous = signal.Severity
		if signal.EntityID == "" {
			t.Fatal("wire signal has no entity id")
		}
	}
	if len(wire) > 60 {
		t.Fatalf("wire was not capped: %d", len(wire))
	}
}

func TestPipelineStatuses(t *testing.T) {
	states := pipeline.States(pipeline.Config{Enabled: []model.LayerID{model.LayerAircraft, model.LayerSeismic}})
	enabled := 0
	for _, state := range states {
		if state.Enabled {
			enabled++
		}
	}
	if enabled != 2 {
		t.Fatalf("enabled = %d, want 2", enabled)
	}

	fetched := pipeline.SyncAll(context.Background(), pipeline.Config{Demo: true, Seed: 1}, nil)
	for _, state := range fetched {
		if !state.Enabled {
			continue
		}
		if state.Status != model.StatusActive {
			t.Fatalf("%s status = %s", state.Def.ID, state.Status)
		}
		if state.Count() == 0 {
			t.Fatalf("%s has no tracks", state.Def.ID)
		}
		if state.LastSuccess.IsZero() {
			t.Fatalf("%s has no sync time", state.Def.ID)
		}
	}
}

func TestSeverityCount(t *testing.T) {
	states := pipeline.SyncAll(context.Background(), pipeline.Config{Demo: true, Seed: 1, EnableAll: true}, nil)
	if count := feeds.CountSeverity(states, 4); count == 0 {
		t.Fatal("expected some severity-4+ events in the demo picture")
	}
}
