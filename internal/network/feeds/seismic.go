package feeds

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// USGS 2.5+ day feed. The 2.5 threshold is the useful cutoff for a situational
// display: all_day adds hundreds of microquakes that would drown the HUD.

const usgsURL = "https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/2.5_day.geojson"

type usgsResponse struct {
	Features []struct {
		ID         string `json:"id"`
		Properties struct {
			Magnitude    float64 `json:"mag"`
			Place        string  `json:"place"`
			Time         int64   `json:"time"`
			Updated      int64   `json:"updated"`
			URL          string  `json:"url"`
			Tsunami      int     `json:"tsunami"`
			Significance int     `json:"sig"`
			Type         string  `json:"type"`
		} `json:"properties"`
		Geometry struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

func fetchSeismic(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	var payload usgsResponse
	if err := getJSON(ctx, client, usgsURL, 20*time.Second, &payload); err != nil {
		return nil, err
	}

	entities := make([]model.Entity, 0, len(payload.Features))
	for _, feature := range payload.Features {
		coordinates := feature.Geometry.Coordinates
		if len(coordinates) < 2 {
			continue
		}
		point := model.LatLon{Lat: coordinates[1], Lon: coordinates[0]}
		if !point.Valid() {
			continue
		}
		depth := 0.0
		if len(coordinates) >= 3 {
			depth = coordinates[2]
		}

		magnitude := feature.Properties.Magnitude
		severity := 1
		switch {
		case magnitude >= 6.5:
			severity = 5
		case magnitude >= 6:
			severity = 5
		case magnitude >= 5:
			severity = 4
		case magnitude >= 4:
			severity = 3
		case magnitude >= 3:
			severity = 2
		}
		if feature.Properties.Tsunami == 1 && severity < 5 {
			severity = 5
		}

		updated := time.Now().UTC()
		if feature.Properties.Time > 0 {
			updated = time.UnixMilli(feature.Properties.Time).UTC()
		}
		detail := fmt.Sprintf("M%.1f · %.0f km deep", magnitude, depth)
		if feature.Properties.Tsunami == 1 {
			detail = "TSUNAMI FLAG · " + detail
		}

		entities = append(entities, model.Entity{
			ID:        "quake:" + feature.ID,
			Layer:     model.LayerSeismic,
			Kind:      model.KindQuake,
			Label:     feature.Properties.Place,
			Detail:    detail,
			Lat:       point.Lat,
			Lon:       point.Lon,
			Magnitude: magnitude,
			Severity:  severity,
			Updated:   updated,
			URL:       feature.Properties.URL,
			Meta: map[string]string{
				"depth":   fmt.Sprintf("%.0f km", depth),
				"mag":     fmt.Sprintf("%.1f", magnitude),
				"tsunami": fmt.Sprintf("%d", feature.Properties.Tsunami),
				"sig":     fmt.Sprintf("%d", feature.Properties.Significance),
				"event":   feature.Properties.Type,
			},
		})
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("USGS returned no located earthquakes")
	}
	newestFirst(entities)
	sort.SliceStable(entities, func(i, j int) bool {
		// Severity first so the wire panel starts with the damaging events.
		if entities[i].SeverityRank() != entities[j].SeverityRank() {
			return entities[i].SeverityRank() > entities[j].SeverityRank()
		}
		return entities[i].Updated.After(entities[j].Updated)
	})
	return entities, nil
}
