package feeds

import (
	"sort"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// BuildWire derives the intelligence wire from live layer state. It is a
// summary, not a second feed: every line is traceable to an entity the operator
// can select on the globe.

func BuildWire(layers []model.LayerState, limit int) []model.Signal {
	if limit <= 0 {
		limit = 60
	}
	signals := make([]model.Signal, 0, limit*2)

	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		def, _ := model.LayerByID(layer.Def.ID)
		code := def.Short
		if code == "" {
			code = string(layer.Def.ID)
		}
		for _, entity := range layer.Entities {
			if entity.SeverityRank() < 3 {
				continue
			}
			// Static reference layers should not flood the wire; only kinetic
			// and conflict signals make the cut.
			switch entity.Kind {
			case model.KindBase, model.KindPort, model.KindAirport, model.KindCamera, model.KindNoGo:
				continue
			}

			at := entity.Updated
			if at.IsZero() {
				at = layer.LastSuccess
			}
			if at.IsZero() {
				at = time.Now().UTC()
			}
			text := entity.Label
			if entity.Detail != "" {
				text += " — " + truncateText(entity.Detail, 74)
			}
			signals = append(signals, model.Signal{
				Time:     at,
				Layer:    entity.Layer,
				EntityID: entity.ID,
				Code:     code,
				Text:     text,
				Severity: entity.SeverityRank(),
			})
		}
	}

	sort.SliceStable(signals, func(i, j int) bool {
		if signals[i].Severity != signals[j].Severity {
			return signals[i].Severity > signals[j].Severity
		}
		return signals[i].Time.After(signals[j].Time)
	})

	if len(signals) > limit {
		signals = signals[:limit]
	}
	return signals
}

// CountSeverity returns how many entities at or above a severity exist. The HUD
// uses it for the THREATCON banner.
func CountSeverity(layers []model.LayerState, minimum int) int {
	count := 0
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		for _, entity := range layer.Entities {
			if entity.SeverityRank() >= minimum {
				count++
			}
		}
	}
	return count
}
