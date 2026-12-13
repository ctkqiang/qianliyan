package tests

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
)

func TestRuntimePathsRespectHomeOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("QIANLIYAN_HOME", home)
	paths := storage.Runtime()
	if paths.Root != filepath.Join(home, ".qianliyan") {
		t.Fatalf("root = %q", paths.Root)
	}
	created, err := storage.EnsureRuntimeDirs()
	if err != nil {
		t.Fatalf("ensure dirs: %v", err)
	}
	if len(created) == 0 {
		t.Fatal("expected first-run directories to be reported as created")
	}
	for _, path := range []string{paths.Root, paths.Cache, paths.Snapshots, paths.Reports, paths.Logs} {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			t.Fatalf("missing runtime dir %s: %v", path, err)
		}
	}
}

func TestCacheRoundTrip(t *testing.T) {
	t.Setenv("QIANLIYAN_HOME", t.TempDir())
	entities := []model.Entity{
		{ID: "quake:test", Layer: model.LayerSeismic, Kind: model.KindQuake, Label: "Test quake", Lat: 10, Lon: 20, Magnitude: 4.2, Severity: 3},
		{ID: "quake:test2", Layer: model.LayerSeismic, Kind: model.KindQuake, Label: "Second", Lat: -10, Lon: -20, Magnitude: 5.0, Severity: 4},
	}
	envelope := storage.CacheEnvelope{
		Layer: model.LayerSeismic, FetchedAt: time.Now().UTC(), Source: "unit-test", Entities: entities,
	}
	if err := storage.WriteCache(envelope); err != nil {
		t.Fatalf("write cache: %v", err)
	}

	loaded, err := storage.ReadCache(model.LayerSeismic)
	if err != nil {
		t.Fatalf("read cache: %v", err)
	}
	if len(loaded.Entities) != 2 || loaded.Source != "unit-test" {
		t.Fatalf("unexpected envelope: %+v", loaded)
	}
	if loaded.Version != storage.CacheVersion {
		t.Fatalf("version = %d", loaded.Version)
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(storage.CachePath(string(model.LayerSeismic)))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("cache mode = %o, want 600", info.Mode().Perm())
		}
	}

	entries, err := storage.ListCache()
	if err != nil || len(entries) != 1 {
		t.Fatalf("list cache = %d entries, err %v", len(entries), err)
	}
	if entries[0].Count != 2 {
		t.Fatalf("entry count = %d", entries[0].Count)
	}

	removed, err := storage.ClearCache()
	if err != nil || removed != 1 {
		t.Fatalf("clear cache = %d, err %v", removed, err)
	}
	if _, err := storage.ReadCache(model.LayerSeismic); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected not-exist after clear, got %v", err)
	}
}

func TestCacheVersionMismatchRejected(t *testing.T) {
	t.Setenv("QIANLIYAN_HOME", t.TempDir())
	if _, err := storage.EnsureRuntimeDirs(); err != nil {
		t.Fatal(err)
	}
	path := storage.CachePath(string(model.LayerHazards))
	if err := os.WriteFile(path, []byte(`{"version":1,"layer":"hazards","entities":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.ReadCache(model.LayerHazards); err == nil {
		t.Fatal("expected version mismatch error")
	}
}

func TestCatalogsLoadAndValidate(t *testing.T) {
	ports, err := storage.LoadPorts()
	if err != nil {
		t.Fatalf("ports: %v", err)
	}
	if len(ports) < 100 {
		t.Fatalf("ports = %d, want >100", len(ports))
	}
	for _, port := range ports[:20] {
		if !(model.LatLon{Lat: port.Lat, Lon: port.Lon}).Valid() {
			t.Fatalf("invalid port coordinates: %+v", port)
		}
	}

	cameras, err := storage.LoadCameras()
	if err != nil || len(cameras) < 50 {
		t.Fatalf("cameras = %d, err %v", len(cameras), err)
	}
	airports, err := storage.LoadAirports()
	if err != nil || len(airports) < 1000 {
		t.Fatalf("airports = %d, err %v", len(airports), err)
	}
	bases, err := storage.LoadBases()
	if err != nil || len(bases) < 50 {
		t.Fatalf("bases = %d, err %v", len(bases), err)
	}
	conflicts, err := storage.LoadConflicts()
	if err != nil || len(conflicts) < 10 {
		t.Fatalf("conflicts = %d, err %v", len(conflicts), err)
	}
	zones, err := storage.LoadNoGoZones()
	if err != nil || len(zones) < 5 {
		t.Fatalf("nogo zones = %d, err %v", len(zones), err)
	}
}

func TestReportWriteAutoPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("QIANLIYAN_HOME", home)
	// ReportPath resolution is enough here; report content is covered by the
	// brief CLI smoke test.
	path, automatic := storage.ReportPath("auto")
	if !automatic {
		t.Fatal("auto report should be flagged automatic")
	}
	if filepath.Dir(path) != filepath.Join(home, ".qianliyan", "reports") {
		t.Fatalf("report path = %q", path)
	}
}

func TestHeadlineCacheRoundTrip(t *testing.T) {
	t.Setenv("QIANLIYAN_HOME", t.TempDir())
	items := []model.Headline{
		{Title: "Test headline", Source: "Test", Category: "WORLD", Severity: 1},
		{Title: "Second headline", Source: "Test", Category: "CONFLICT", Severity: 3},
	}
	if err := storage.WriteHeadlines(storage.HeadlineEnvelope{FetchedAt: time.Now().UTC(), Items: items}); err != nil {
		t.Fatalf("write headlines: %v", err)
	}
	envelope, err := storage.ReadHeadlines()
	if err != nil {
		t.Fatalf("read headlines: %v", err)
	}
	if len(envelope.Items) != 2 || envelope.Items[1].Title != "Second headline" {
		t.Fatalf("unexpected envelope: %+v", envelope)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(storage.HeadlinePath())
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("headline cache mode = %o", info.Mode().Perm())
		}
	}
}
