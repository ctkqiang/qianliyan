package feeds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
)

// Aircraft ingest.
//
// OpenSky's global snapshot is the best single request for a world view, but
// anonymous access is credit-limited (400/day). The layer therefore refreshes
// every 15 minutes rather than every 15 seconds, and falls back to a regional
// adsb.lol sweep when OpenSky is rate-limited. Manual refresh exists for the
// moment an operator actually needs a fresh picture.

const openSkyURL = "https://opensky-network.org/api/states/all"

type openSkyResponse struct {
	Time   int64   `json:"time"`
	States [][]any `json:"states"`
}

func fetchAircraft(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	entities, openSkyErr := fetchOpenSky(ctx, client)
	if openSkyErr == nil && len(entities) > 0 {
		return capEntities(entities, resultLimit()), nil
	}

	fallback, mirrorErr := fetchAdsbMirrors(ctx, client)
	if len(fallback) > 0 {
		return capEntities(fallback, resultLimit()), nil
	}

	if openSkyErr != nil && mirrorErr != nil {
		return nil, fmt.Errorf("opensky: %v; adsb mirrors: %v", openSkyErr, mirrorErr)
	}
	if openSkyErr != nil {
		return nil, openSkyErr
	}
	return nil, mirrorErr
}

func fetchOpenSky(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	var payload openSkyResponse
	if err := getJSON(ctx, client, openSkyURL, 25*time.Second, &payload); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	entities := make([]model.Entity, 0, len(payload.States))

	for _, state := range payload.States {
		if len(state) < 11 {
			continue
		}
		latitude, latOK := numberAt(state, 6)
		longitude, lonOK := numberAt(state, 5)
		if !latOK || !lonOK || latitude == 0 && longitude == 0 {
			continue
		}

		callsign := strings.TrimSpace(stringAt(state, 1))
		icao := strings.TrimSpace(stringAt(state, 0))
		if callsign == "" {
			callsign = strings.ToUpper(icao)
		}
		if callsign == "" {
			continue
		}

		altitude, _ := numberAt(state, 13)
		if altitude == 0 {
			altitude, _ = numberAt(state, 7)
		}
		velocity, _ := numberAt(state, 9)
		heading, _ := numberAt(state, 10)
		onGround, _ := stateAt(state, 8).(bool)
		if onGround {
			altitude = 0
		}

		entity := model.Entity{
			ID:       "icao:" + icao,
			Layer:    model.LayerAircraft,
			Kind:     model.KindAircraft,
			Label:    callsign,
			Lat:      latitude,
			Lon:      longitude,
			Altitude: altitude,
			Speed:    velocity * 1.94384, // m/s → knots
			Heading:  heading,
			Severity: 1,
			Updated:  now,
			Meta: map[string]string{
				"src":    "OpenSky",
				"icao":   icao,
				"origin": strings.TrimSpace(stringAt(state, 2)),
				"squawk": strings.TrimSpace(stringAt(state, 14)),
			},
		}
		entity.Detail = fmt.Sprintf("%s · %s", geo.FormatAltitude(altitude), geo.FormatSpeed(entity.Speed))
		entities = append(entities, entity)
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("OpenSky returned no positions")
	}
	return entities, nil
}

// adsbCenters covers the populated world with 250 NM radius queries, which is
// the maximum adsb.lol allows. Oceans remain sparse by design; OpenSky covers
// them when its quota allows.
var adsbCenters = []struct {
	Lat float64
	Lon float64
}{
	{40, -74},  // US east
	{37, -122}, // US west
	{29, -95},  // US gulf
	{51, 4},    // Europe west
	{52, 30},   // Europe east
	{26, 45},   // Gulf
	{22, 78},   // India
	{35, 118},  // China east
	{39, 116},  // China north
	{36, 138},  // Japan / Korea
	{1, 104},   // Southeast Asia
	{-33, 151}, // Australia east
	{-23, -46}, // Brazil
	{6, 3},     // West Africa
	{55, 37},   // Russia west
	{-26, 28},  // South Africa
}

type adsbResponse struct {
	AC []adsbAircraft `json:"ac"`
}

type adsbAircraft struct {
	Hex       string          `json:"hex"`
	Flight    string          `json:"flight"`
	Lat       *float64        `json:"lat"`
	Lon       *float64        `json:"lon"`
	AltBaro   json.RawMessage `json:"alt_baro"`
	AltGeom   *float64        `json:"alt_geom"`
	GS        *float64        `json:"gs"`
	Track     *float64        `json:"track"`
	Type      string          `json:"t"`
	Reg       string          `json:"r"`
	OwnOp     string          `json:"ownOp"`
	Squawk    string          `json:"squawk"`
	Emergency string          `json:"emergency"`
	DbFlags   int             `json:"dbFlags"`
}

func fetchAdsbMirrors(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	now := time.Now().UTC()
	results := make(chan []model.Entity, len(adsbCenters))
	var waitGroup sync.WaitGroup
	semaphore := make(chan struct{}, 5)
	var firstErr error
	var errorMu sync.Mutex

	for _, center := range adsbCenters {
		waitGroup.Add(1)
		go func(lat, lon float64) {
			defer waitGroup.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			url := fmt.Sprintf("https://api.adsb.lol/v2/point/%.0f/%.0f/250", lat, lon)
			var payload adsbResponse
			if err := getJSON(ctx, client, url, 10*time.Second, &payload); err != nil {
				errorMu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				errorMu.Unlock()
				return
			}
			entities := make([]model.Entity, 0, len(payload.AC))
			for _, aircraft := range payload.AC {
				if aircraft.Lat == nil || aircraft.Lon == nil {
					continue
				}
				entity, ok := aircraftEntity(aircraft, now)
				if ok {
					entities = append(entities, entity)
				}
			}
			results <- entities
		}(center.Lat, center.Lon)
	}

	waitGroup.Wait()
	close(results)

	merged := make([]model.Entity, 0, 2000)
	for batch := range results {
		merged = append(merged, batch...)
	}
	merged = dedupe(merged)

	if len(merged) == 0 {
		if firstErr != nil {
			return nil, firstErr
		}
		return nil, fmt.Errorf("adsb.lol returned no positions")
	}
	return merged, nil
}

func aircraftEntity(aircraft adsbAircraft, now time.Time) (model.Entity, bool) {
	latitude := *aircraft.Lat
	longitude := *aircraft.Lon
	if latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180 {
		return model.Entity{}, false
	}

	callsign := strings.TrimSpace(aircraft.Flight)
	label := callsign
	if label == "" {
		label = strings.ToUpper(strings.TrimSpace(aircraft.Reg))
	}
	if label == "" {
		label = strings.ToUpper(aircraft.Hex)
	}
	if label == "" {
		return model.Entity{}, false
	}

	altitude := parseAltitude(aircraft.AltBaro)
	if altitude == 0 && aircraft.AltGeom != nil {
		altitude = *aircraft.AltGeom
	}
	speed := 0.0
	if aircraft.GS != nil {
		speed = *aircraft.GS
	}
	heading := 0.0
	if aircraft.Track != nil {
		heading = *aircraft.Track
	}

	military := aircraft.DbFlags&1 != 0 || looksMilitary(callsign, aircraft.OwnOp)
	severity := 1
	if military {
		severity = 3
	}
	emergency := strings.ToLower(strings.TrimSpace(aircraft.Emergency))
	if emergency != "" && emergency != "none" && emergency != "no emergency" {
		severity = 5
	}

	meta := map[string]string{
		"src": "adsb.lol",
		"hex": strings.ToUpper(aircraft.Hex),
	}
	if aircraft.Type != "" {
		meta["type"] = aircraft.Type
	}
	if aircraft.Reg != "" {
		meta["reg"] = aircraft.Reg
	}
	if aircraft.OwnOp != "" {
		meta["operator"] = aircraft.OwnOp
	}
	if aircraft.Squawk != "" {
		meta["squawk"] = aircraft.Squawk
	}
	if military {
		meta["mil"] = "1"
	}
	if emergency != "" && emergency != "none" {
		meta["emergency"] = aircraft.Emergency
	}

	detail := geo.FormatAltitude(altitude) + " · " + geo.FormatSpeed(speed)
	if aircraft.Type != "" {
		detail = aircraft.Type + " · " + detail
	}
	if military {
		detail = "MIL · " + detail
	}
	if emergency != "" && emergency != "none" {
		detail = "EMERGENCY · " + detail
	}

	return model.Entity{
		ID:       "icao:" + strings.ToLower(aircraft.Hex),
		Layer:    model.LayerAircraft,
		Kind:     model.KindAircraft,
		Label:    strings.TrimSpace(label),
		Detail:   detail,
		Lat:      latitude,
		Lon:      longitude,
		Altitude: altitude,
		Speed:    speed,
		Heading:  heading,
		Severity: severity,
		Updated:  now,
		Meta:     meta,
	}, true
}

// parseAltitude accepts both numeric altitude and the literal "ground" that
// readsb emits for surface tracks.
func parseAltitude(raw json.RawMessage) float64 {
	if len(raw) == 0 {
		return 0
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err == nil {
		return value
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		var ground float64
		if _, err := fmt.Sscanf(text, "%f", &ground); err == nil {
			return ground
		}
	}
	return 0
}

func looksMilitary(callsign, operator string) bool {
	operator = strings.ToLower(operator)
	for _, token := range []string{"air force", "navy", "army", "marine", "coast guard", "nato", "luftwaffe", "royal air force"} {
		if strings.Contains(operator, token) {
			return true
		}
	}

	callsign = strings.ToUpper(strings.TrimSpace(callsign))
	for _, prefix := range []string{"RCH", "REACH", "SAM", "CNV", "FORTE", "HOMER", "GOLD", "SPAR", "TITAN", "IRON", "VALOR", "HERKY", "DUKE", "JAKE", "MAGMA", "PAT", "NATO", "CFC", "RRR", "ASY"} {
		if strings.HasPrefix(callsign, prefix) {
			return true
		}
	}
	return false
}

// stateAt and numberAt read OpenSky's positional arrays. Using helpers instead
// of a 17-field struct makes a protocol change obvious at the call site.
func stateAt(state []any, index int) any {
	if index < 0 || index >= len(state) {
		return nil
	}
	return state[index]
}

func numberAt(state []any, index int) (float64, bool) {
	value, ok := stateAt(state, index).(float64)
	return value, ok
}

func stringAt(state []any, index int) string {
	value, ok := stateAt(state, index).(string)
	if !ok {
		return ""
	}
	return value
}
