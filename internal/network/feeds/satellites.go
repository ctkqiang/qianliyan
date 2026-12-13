package feeds

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
)

// Satellite ingest.
//
// TLEs change slowly (a few times a day), but positions change every second.
// The fetcher therefore caches element sets for six hours and re-propagates on
// every call, so a 30-second layer refresh costs almost no network traffic.
//
// CelesTrak is reachable over both schemes; HTTP is tried first because some
// networks block the HTTPS endpoint while leaving the legacy one open.

const tleTTL = 6 * time.Hour

var tleGroups = []string{"stations", "visual", "gps-ops"}

var tleCache struct {
	sync.Mutex
	fetched time.Time
	sets    []geo.TLE
	crewed  map[int]bool
	source  string
}

func fetchSatellites(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	sets, crewed, err := loadTLEs(ctx, client)
	if err != nil && len(sets) == 0 {
		return nil, err
	}

	now := time.Now().UTC()
	entities := make([]model.Entity, 0, len(sets))

	for _, set := range sets {
		sub, ok := set.Propagate(now)
		if !ok {
			continue
		}
		periodMinutes := 1440 / set.MeanMotion
		orbit := orbitClass(sub.Altitude, periodMinutes)
		severity := 1
		if crewed[set.NoradID] {
			severity = 2
		}

		detail := fmt.Sprintf("%s · %.0f km · %.1f min", orbit, sub.Altitude, periodMinutes)
		entities = append(entities, model.Entity{
			ID:       fmt.Sprintf("sat:%d", set.NoradID),
			Layer:    model.LayerSatellites,
			Kind:     model.KindSatellite,
			Label:    strings.TrimSpace(set.Name),
			Detail:   detail,
			Lat:      sub.Position.Lat,
			Lon:      sub.Position.Lon,
			Altitude: sub.Altitude * 1000,
			Speed:    orbitalSpeed(set, sub),
			Severity: severity,
			Updated:  now,
			Meta: map[string]string{
				"norad":  fmt.Sprintf("%d", set.NoradID),
				"incl":   fmt.Sprintf("%.2f°", set.Inclination),
				"period": fmt.Sprintf("%.1f min", periodMinutes),
				"orbit":  orbit,
				"epoch":  set.Epoch.UTC().Format("2006-01-02"),
			},
		})
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("no satellite positions could be propagated")
	}
	sort.SliceStable(entities, func(i, j int) bool { return entities[i].Label < entities[j].Label })
	return entities, nil
}

func loadTLEs(ctx context.Context, client *http.Client) ([]geo.TLE, map[int]bool, error) {
	tleCache.Lock()
	if len(tleCache.sets) > 0 && time.Since(tleCache.fetched) < tleTTL {
		sets := tleCache.sets
		crewed := tleCache.crewed
		tleCache.Unlock()
		return sets, crewed, nil
	}
	staleSets := append([]geo.TLE(nil), tleCache.sets...)
	staleCrewed := tleCache.crewed
	tleCache.Unlock()

	type groupResult struct {
		sets   []geo.TLE
		crewed map[int]bool
		name   string
		err    error
	}

	results := make(chan groupResult, len(tleGroups))
	for _, group := range tleGroups {
		go func(group string) {
			sets, err := fetchTLEGroup(ctx, client, group)
			crewed := map[int]bool{}
			if group == "stations" {
				for _, set := range sets {
					crewed[set.NoradID] = true
				}
			}
			results <- groupResult{sets: sets, crewed: crewed, name: group, err: err}
		}(group)
	}

	var merged []geo.TLE
	crewed := map[int]bool{}
	used := make([]string, 0, len(tleGroups))
	var firstErr error

	for range tleGroups {
		result := <-results
		if result.err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", result.name, result.err)
			}
			continue
		}
		merged = append(merged, result.sets...)
		for norad := range result.crewed {
			crewed[norad] = true
		}
		used = append(used, result.name)
	}

	if len(merged) == 0 {
		if len(staleSets) > 0 {
			return staleSets, staleCrewed, fmt.Errorf("celestrak unavailable (%v); using %d cached elements", firstErr, len(staleSets))
		}
		return nil, nil, firstErr
	}

	merged = dedupeTLEs(merged)

	tleCache.Lock()
	tleCache.sets = merged
	tleCache.crewed = crewed
	tleCache.fetched = time.Now()
	tleCache.source = strings.Join(used, "+")
	tleCache.Unlock()

	return merged, crewed, nil
}

func fetchTLEGroup(ctx context.Context, client *http.Client, group string) ([]geo.TLE, error) {
	urls := []string{
		fmt.Sprintf("http://celestrak.org/NORAD/elements/gp.php?GROUP=%s&FORMAT=tle", group),
		fmt.Sprintf("https://celestrak.org/NORAD/elements/gp.php?GROUP=%s&FORMAT=tle", group),
	}
	var lastErr error
	for _, url := range urls {
		body, err := get(ctx, client, url, 20*time.Second, "text/plain")
		if err != nil {
			lastErr = err
			continue
		}
		sets := geo.ParseTLEs(string(body))
		if len(sets) == 0 {
			lastErr = fmt.Errorf("%s returned no parsable TLEs", url)
			continue
		}
		return sets, nil
	}
	return nil, lastErr
}

func dedupeTLEs(sets []geo.TLE) []geo.TLE {
	seen := make(map[int]struct{}, len(sets))
	kept := sets[:0]
	for _, set := range sets {
		if _, exists := seen[set.NoradID]; exists {
			continue
		}
		seen[set.NoradID] = struct{}{}
		kept = append(kept, set)
	}
	return kept
}

func orbitClass(altitudeKM, periodMinutes float64) string {
	switch {
	case altitudeKM < 2000:
		return "LEO"
	case periodMinutes >= 1400 && periodMinutes <= 1480:
		return "GEO"
	case altitudeKM < 30000:
		return "MEO"
	default:
		return "HEO"
	}
}

// orbitalSpeed is the vis-viva speed in knots, used for the inspector only.
func orbitalSpeed(set geo.TLE, sub geo.SubPoint) float64 {
	if set.MeanMotion <= 0 {
		return 0
	}
	kmPerSecond := 2 * 3.141592653589793 * sub.Radius / (86400 / set.MeanMotion)
	return kmPerSecond * 1943.844
}
