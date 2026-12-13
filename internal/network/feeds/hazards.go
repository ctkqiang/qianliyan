package feeds

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// NASA EONET open events: wildfires, storms, volcanoes, floods, drought.
// EONET returns both points and polygons; polygons are reduced to a centroid so
// the terminal has a single marker to draw.

const eonetURL = "https://eonet.gsfc.nasa.gov/api/v3/events?status=open&limit=400"

type eonetResponse struct {
	Events []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Link        string `json:"link"`
		Categories  []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"categories"`
		Sources []struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"sources"`
		Geometry []struct {
			Type           string          `json:"type"`
			Date           string          `json:"date"`
			Coordinates    json.RawMessage `json:"coordinates"`
			MagnitudeValue *float64        `json:"magnitudeValue"`
			MagnitudeUnit  string          `json:"magnitudeUnit"`
		} `json:"geometry"`
	} `json:"events"`
}

var hazardSeverity = map[string]int{
	"wildfires":           3,
	"severeStorms":        4,
	"volcanoes":           4,
	"floods":              3,
	"drought":             2,
	"dustHaze":            2,
	"earthquakes":         4,
	"landslides":          3,
	"seaLakeIce":          2,
	"temperatureExtremes": 3,
	"snow":                2,
	"manmade":             3,
	"waterColor":          1,
}

func fetchHazards(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	var payload eonetResponse
	if err := getJSON(ctx, client, eonetURL, 25*time.Second, &payload); err != nil {
		return nil, err
	}

	entities := make([]model.Entity, 0, len(payload.Events))
	for _, event := range payload.Events {
		if len(event.Geometry) == 0 {
			continue
		}
		// Newest geometry wins: an event that has moved is best represented by
		// its latest fix.
		var point model.LatLon
		var found bool
		var geometryDate time.Time
		var magnitude *float64
		var magnitudeUnit string
		for index := len(event.Geometry) - 1; index >= 0; index-- {
			geometry := event.Geometry[index]
			if candidate, ok := unwrapPoint(geometry.Coordinates); ok {
				point = candidate
				found = true
				if geometry.Date != "" {
					geometryDate, _ = time.Parse(time.RFC3339, geometry.Date)
				}
				magnitude = geometry.MagnitudeValue
				magnitudeUnit = geometry.MagnitudeUnit
				break
			}
		}
		if !found {
			continue
		}

		categoryID := "unknown"
		categoryTitle := "Event"
		if len(event.Categories) > 0 {
			categoryID = event.Categories[0].ID
			categoryTitle = event.Categories[0].Title
		}
		severity := hazardSeverity[categoryID]
		if severity == 0 {
			severity = 2
		}
		if magnitude != nil && *magnitude >= 1000 {
			severity++
			if severity > 5 {
				severity = 5
			}
		}

		detail := categoryTitle
		if magnitude != nil {
			detail = fmt.Sprintf("%s · %s %s", categoryTitle, trimFloat(*magnitude), magnitudeUnit)
		} else if event.Description != "" {
			detail = categoryTitle + " · " + truncateText(event.Description, 60)
		}

		sourceURL := event.Link
		if len(event.Sources) > 0 && event.Sources[0].URL != "" {
			sourceURL = event.Sources[0].URL
		}
		meta := map[string]string{
			"category": categoryID,
			"sources":  fmt.Sprintf("%d", len(event.Sources)),
		}
		if magnitude != nil {
			meta["magnitude"] = trimFloat(*magnitude) + " " + magnitudeUnit
		}

		entities = append(entities, model.Entity{
			ID:       "eonet:" + event.ID,
			Layer:    model.LayerHazards,
			Kind:     model.KindHazard,
			Label:    event.Title,
			Detail:   detail,
			Lat:      point.Lat,
			Lon:      point.Lon,
			Severity: severity,
			Updated:  geometryDate,
			URL:      sourceURL,
			Meta:     meta,
		})
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("EONET returned no located events")
	}
	return capEntities(entities, 400), nil
}

func trimFloat(value float64) string {
	return strings.TrimSuffix(strings.TrimSuffix(fmt.Sprintf("%.2f", value), "0"), ".")
}

func truncateText(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) <= limit {
		return text
	}
	return text[:limit-1] + "…"
}
