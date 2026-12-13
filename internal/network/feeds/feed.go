// Package feeds turns public open-data APIs into model.Entity slices and
// handles the offline story: every live layer has a cache, and every static
// layer has an embedded catalog.
//
// One rule keeps this package honest: a parser never fabricates coordinates. If
// a feed item has no geometry it is dropped, and the count of dropped items is
// reported through the source detail.
package feeds

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/constants"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
)

// Fetcher describes one layer's source. Live fetchers touch the network; static
// fetchers only decode embedded catalogs and are safe offline.
type Fetcher struct {
	Layer   model.LayerID
	Name    string
	Source  string
	Timeout time.Duration
	Live    bool
	Fetch   func(ctx context.Context, client *http.Client) ([]model.Entity, error)
}

// All returns the registry in the same order as model.DefaultLayers.
func All() []Fetcher {
	return []Fetcher{
		{Layer: model.LayerAircraft, Name: "aircraft", Source: "OpenSky / adsb.lol", Live: true, Timeout: 30 * time.Second, Fetch: fetchAircraft},
		{Layer: model.LayerSatellites, Name: "satellites", Source: "CelesTrak", Live: true, Timeout: 30 * time.Second, Fetch: fetchSatellites},
		{Layer: model.LayerSeismic, Name: "seismic", Source: "USGS", Live: true, Timeout: 20 * time.Second, Fetch: fetchSeismic},
		{Layer: model.LayerHazards, Name: "hazards", Source: "NASA EONET", Live: true, Timeout: 25 * time.Second, Fetch: fetchHazards},
		{Layer: model.LayerWeather, Name: "weather", Source: "NOAA / NWS", Live: true, Timeout: 25 * time.Second, Fetch: fetchWeather},
		{Layer: model.LayerConflicts, Name: "conflicts", Source: "embedded OSINT", Live: false, Fetch: staticConflicts},
		{Layer: model.LayerBases, Name: "bases", Source: "embedded OSINT", Live: false, Fetch: staticBases},
		{Layer: model.LayerPorts, Name: "ports", Source: "NGA WPI (embedded)", Live: false, Fetch: staticPorts},
		{Layer: model.LayerCCTV, Name: "cctv", Source: "public cameras (embedded)", Live: false, Fetch: staticCameras},
		{Layer: model.LayerAirports, Name: "airports", Source: "OurAirports (embedded)", Live: false, Fetch: staticAirports},
		{Layer: model.LayerNoGo, Name: "nogozones", Source: "embedded OSINT", Live: false, Fetch: staticNoGoZones},
	}
}

// ByLayer resolves a fetcher for a layer id.
func ByLayer(layer model.LayerID) (Fetcher, bool) {
	for _, fetcher := range All() {
		if fetcher.Layer == layer {
			return fetcher, true
		}
	}
	return Fetcher{}, false
}

// NewClient builds the shared HTTP client. Timeouts are applied per request so
// a slow source cannot pin the client forever, and HTTP/2 is preferred because
// every upstream here supports it.
func NewClient() *http.Client {
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          64,
		MaxIdleConnsPerHost:   8,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		ForceAttemptHTTP2:     true,
	}
	return &http.Client{Transport: transport}
}

// get performs one bounded GET. Bodies are capped at 32 MiB: enough for a
// global snapshot, small enough that a hostile endpoint cannot exhaust memory.
func get(ctx context.Context, client *http.Client, url string, timeout time.Duration, accept string) ([]byte, error) {
	if timeout <= 0 {
		timeout = constants.DEFAULT_TIMEOUT * time.Second
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", constants.USER_AGENT)
	request.Header.Set("Accept", accept)

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		preview, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return nil, fmt.Errorf("%s: HTTP %d %s", url, response.StatusCode, strings.TrimSpace(string(preview)))
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 32<<20))
	if err != nil {
		return nil, err
	}
	return body, nil
}

func getJSON(ctx context.Context, client *http.Client, url string, timeout time.Duration, target any) error {
	body, err := get(ctx, client, url, timeout, "application/json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, target); err != nil {
		return fmt.Errorf("%s: invalid JSON: %w", url, err)
	}
	return nil
}

// SyncOptions controls cache behaviour for one layer sync.
type SyncOptions struct {
	Offline  bool
	CacheTTL time.Duration
}

// Sync fetches a layer, writes a cache envelope on success, and falls back to
// the cache when the network or the upstream fails. The returned error is
// non-nil when live data could not be refreshed, even if cached data is
// present; callers render CACHED/OFFLINE from that signal.
func Sync(ctx context.Context, fetcher Fetcher, client *http.Client, options SyncOptions) model.FeedResult {
	result := model.FeedResult{Layer: fetcher.Layer, Source: fetcher.Source}
	started := time.Now()

	if !fetcher.Live {
		entities, err := fetcher.Fetch(ctx, client)
		result.Entities = entities
		result.Elapsed = time.Since(started)
		result.FetchedAt = time.Now()
		if err != nil {
			result.Err = err
		}
		return result
	}

	if !options.Offline {
		entities, err := fetcher.Fetch(ctx, client)
		result.Elapsed = time.Since(started)
		if err == nil && len(entities) > 0 {
			result.Entities = entities
			result.FetchedAt = time.Now()
			_ = storage.WriteCache(storage.CacheEnvelope{
				Layer: fetcher.Layer, FetchedAt: result.FetchedAt,
				Source: fetcher.Source, Entities: entities,
			})
			return result
		}
		if err == nil {
			err = errors.New("source returned zero usable records")
		}
		result.Err = err
	}

	envelope, cacheErr := storage.ReadCache(fetcher.Layer)
	if cacheErr == nil && len(envelope.Entities) > 0 {
		result.Entities = envelope.Entities
		result.FetchedAt = envelope.FetchedAt
		result.Source = envelope.Source
		result.FromCache = true
		if result.Err == nil {
			result.Err = fmt.Errorf("offline mode: showing cache from %s", envelope.FetchedAt.UTC().Format(time.RFC3339))
		}
		return result
	}

	if result.Err == nil {
		if options.Offline {
			result.Err = fmt.Errorf("offline and no cache for %s", fetcher.Layer)
		} else {
			result.Err = fmt.Errorf("no live data and no cache for %s", fetcher.Layer)
		}
	}
	return result
}

// ProbeAll runs every layer once, concurrently, for `feeds` and `layers`.
// Results are ordered like the catalogue, not by completion time, so repeated
// runs are diffable.
type Health struct {
	Layer     model.LayerID
	Name      string
	Source    string
	Live      bool
	Count     int
	Elapsed   time.Duration
	Err       error
	FromCache bool
}

func ProbeAll(ctx context.Context, client *http.Client, options SyncOptions) []Health {
	fetchers := All()
	results := make([]Health, len(fetchers))
	done := make(chan struct{}, len(fetchers))

	for index, fetcher := range fetchers {
		go func(index int, fetcher Fetcher) {
			result := Sync(ctx, fetcher, client, options)
			results[index] = Health{
				Layer: result.Layer, Name: fetcher.Name, Source: result.Source, Live: fetcher.Live,
				Count: len(result.Entities), Elapsed: result.Elapsed, Err: result.Err, FromCache: result.FromCache,
			}
			done <- struct{}{}
		}(index, fetcher)
	}

	for range fetchers {
		<-done
	}
	return results
}

// capEntities bounds a layer without biasing toward the first records. It keeps
// high-severity items and samples the remainder evenly.
func capEntities(entities []model.Entity, limit int) []model.Entity {
	if limit <= 0 || len(entities) <= limit {
		return entities
	}
	urgent := make([]model.Entity, 0, 64)
	rest := make([]model.Entity, 0, len(entities))
	for _, entity := range entities {
		if entity.SeverityRank() >= 4 {
			urgent = append(urgent, entity)
		} else {
			rest = append(rest, entity)
		}
	}
	if len(urgent) >= limit {
		return urgent[:limit]
	}
	budget := limit - len(urgent)
	stride := float64(len(rest)) / float64(budget)
	for index := 0; index < budget; index++ {
		position := int(float64(index) * stride)
		urgent = append(urgent, rest[position])
	}
	return urgent
}

// severityFromValue maps a 0..1 intensity to the 1..5 HUD scale.
func severityFromValue(value float64) int {
	switch {
	case value >= 0.85:
		return 5
	case value >= 0.65:
		return 4
	case value >= 0.4:
		return 3
	case value >= 0.2:
		return 2
	default:
		return 1
	}
}

func resultLimit() int { return constants.MAX_ENTITIES_LAYER }

// entityKey is a stable de-duplication key across feeds.
func entityKey(entityID string) string { return strings.ToLower(strings.TrimSpace(entityID)) }

// dedupe keeps the first occurrence of each ID and returns the input order.
func dedupe(entities []model.Entity) []model.Entity {
	seen := make(map[string]struct{}, len(entities))
	kept := entities[:0]
	for _, entity := range entities {
		key := entityKey(entity.ID)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		kept = append(kept, entity)
	}
	return kept
}

// newestFirst sorts by Updated descending, then label.
func newestFirst(entities []model.Entity) {
	sort.SliceStable(entities, func(i, j int) bool {
		if entities[i].Updated.Equal(entities[j].Updated) {
			return entities[i].Label < entities[j].Label
		}
		return entities[i].Updated.After(entities[j].Updated)
	})
}

// isMissingCache reports a cache-miss error, used to keep UI text specific.
func isMissingCache(err error) bool { return errors.Is(err, os.ErrNotExist) }
