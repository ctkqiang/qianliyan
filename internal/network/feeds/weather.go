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

// NOAA/NWS active severe and extreme alerts. Most CAP alerts have no geometry
// (they reference forecast zones), so the layer only plots the subset that does.
// That is a deliberate trade: a marker at a guessed location would be worse
// than a smaller honest count.

const nwsURL = "https://api.weather.gov/alerts/active?severity=Severe,Extreme"

type nwsResponse struct {
	Features []struct {
		Properties struct {
			ID         string `json:"id"`
			AreaDesc   string `json:"areaDesc"`
			Event      string `json:"event"`
			Severity   string `json:"severity"`
			Urgency    string `json:"urgency"`
			Certainty  string `json:"certainty"`
			Headline   string `json:"headline"`
			Sent       string `json:"sent"`
			Onset      string `json:"onset"`
			Expires    string `json:"expires"`
			SenderName string `json:"senderName"`
		} `json:"properties"`
		Geometry *struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

var alertSeverity = map[string]int{
	"Extreme":  5,
	"Severe":   4,
	"Moderate": 3,
	"Minor":    2,
	"Unknown":  1,
}

func fetchWeather(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	var payload nwsResponse
	body, err := get(ctx, client, nwsURL, 25*time.Second, "application/geo+json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("NWS: invalid JSON: %w", err)
	}

	entities := make([]model.Entity, 0, len(payload.Features))
	unmapped := 0
	for _, feature := range payload.Features {
		if feature.Geometry == nil {
			unmapped++
			continue
		}
		point, ok := unwrapPoint(feature.Geometry.Coordinates)
		if !ok {
			unmapped++
			continue
		}

		severity := alertSeverity[feature.Properties.Severity]
		if severity == 0 {
			severity = 2
		}
		if strings.EqualFold(feature.Properties.Urgency, "Immediate") && severity < 5 {
			severity++
		}

		updated := time.Now().UTC()
		for _, candidate := range []string{feature.Properties.Onset, feature.Properties.Sent} {
			if candidate == "" {
				continue
			}
			if parsed, err := time.Parse(time.RFC3339, candidate); err == nil {
				updated = parsed
				break
			}
		}

		headline := feature.Properties.Headline
		if headline == "" {
			headline = feature.Properties.AreaDesc
		}

		entities = append(entities, model.Entity{
			ID:       "nws:" + feature.Properties.ID,
			Layer:    model.LayerWeather,
			Kind:     model.KindAlert,
			Label:    feature.Properties.Event,
			Detail:   truncateText(headline, 80),
			Lat:      point.Lat,
			Lon:      point.Lon,
			Severity: severity,
			Updated:  updated,
			Meta: map[string]string{
				"severity":  feature.Properties.Severity,
				"urgency":   feature.Properties.Urgency,
				"certainty": feature.Properties.Certainty,
				"area":      truncateText(feature.Properties.AreaDesc, 120),
				"sender":    feature.Properties.SenderName,
				"expires":   feature.Properties.Expires,
			},
		})
	}

	if len(entities) == 0 {
		return nil, fmt.Errorf("NWS returned %d alerts but none with mapped geometry", unmapped)
	}
	return capEntities(entities, 300), nil
}
