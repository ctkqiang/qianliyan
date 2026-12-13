package feeds

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
)

// Static reference layers. Their "fetch" functions only decode embedded
// catalogs: no network, no cache, no failure modes beyond a corrupt binary.

func staticConflicts(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	conflicts, err := storage.LoadConflicts()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(conflicts))
	for _, conflict := range conflicts {
		severity := conflict.Intensity
		if severity < 1 {
			severity = 1
		}
		if severity > 5 {
			severity = 5
		}
		entities = append(entities, model.Entity{
			ID:       "conflict:" + slugify(conflict.Name),
			Layer:    model.LayerConflicts,
			Kind:     model.KindConflict,
			Label:    conflict.Name,
			Detail:   conflict.Parties + " · since " + conflict.Since,
			Lat:      conflict.Lat,
			Lon:      conflict.Lon,
			Severity: severity,
			Updated:  time.Time{},
			Meta: map[string]string{
				"parties": conflict.Parties,
				"since":   conflict.Since,
				"note":    conflict.Note,
			},
		})
	}
	return entities, nil
}

func staticBases(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	bases, err := storage.LoadBases()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(bases))
	for _, base := range bases {
		detail := strings.TrimSpace(base.Operator)
		if base.Role != "" {
			detail = strings.TrimSpace(detail + " · " + base.Role)
		}
		entities = append(entities, model.Entity{
			ID:       "base:" + slugify(base.Name),
			Layer:    model.LayerBases,
			Kind:     model.KindBase,
			Label:    base.Name,
			Detail:   detail,
			Lat:      base.Lat,
			Lon:      base.Lon,
			Severity: 2,
			Meta:     map[string]string{"country": base.Country, "operator": base.Operator, "role": base.Role},
		})
	}
	return entities, nil
}

func staticPorts(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	ports, err := storage.LoadPorts()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(ports))
	for _, port := range ports {
		detail := port.Country
		if port.Size != "" {
			detail += " · " + strings.ToLower(port.Size) + " port"
		}
		if port.Type != "" {
			detail += " · " + port.Type
		}
		entities = append(entities, model.Entity{
			ID:       "port:" + slugify(port.Country) + ":" + slugify(port.Name),
			Layer:    model.LayerPorts,
			Kind:     model.KindPort,
			Label:    port.Name,
			Detail:   detail,
			Lat:      port.Lat,
			Lon:      port.Lon,
			Severity: 1,
			Meta:     map[string]string{"country": port.Country, "size": port.Size, "type": port.Type},
		})
	}
	return entities, nil
}

func staticCameras(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	cameras, err := storage.LoadCameras()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(cameras))
	for _, camera := range cameras {
		detail := strings.TrimSpace(camera.Provider)
		if camera.City != "" {
			detail = strings.TrimSpace(detail + " · " + camera.City)
		}
		if camera.Live {
			detail += " · LIVE"
		}
		entities = append(entities, model.Entity{
			ID:       "cam:" + camera.ID,
			Layer:    model.LayerCCTV,
			Kind:     model.KindCamera,
			Label:    camera.Name,
			Detail:   detail,
			Lat:      camera.Lat,
			Lon:      camera.Lon,
			Severity: 1,
			Updated:  time.Time{},
			URL:      camera.URL,
			Meta: map[string]string{
				"provider": camera.Provider,
				"city":     camera.City,
				"live":     strconv.FormatBool(camera.Live),
			},
		})
	}
	return entities, nil
}

func staticAirports(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	airports, err := storage.LoadAirports()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(airports))
	for _, airport := range airports {
		detail := airport.Name
		if airport.City != "" {
			detail += " · " + airport.City
		}
		if airport.Country != "" {
			detail += " · " + airport.Country
		}
		entities = append(entities, model.Entity{
			ID:       "airport:" + airport.IATA,
			Layer:    model.LayerAirports,
			Kind:     model.KindAirport,
			Label:    airport.IATA,
			Detail:   detail,
			Lat:      airport.Lat,
			Lon:      airport.Lon,
			Severity: 1,
			Meta:     map[string]string{"name": airport.Name, "city": airport.City, "country": airport.Country, "iata": airport.IATA},
		})
	}
	return entities, nil
}

func staticNoGoZones(ctx context.Context, client *http.Client) ([]model.Entity, error) {
	zones, err := storage.LoadNoGoZones()
	if err != nil {
		return nil, err
	}
	entities := make([]model.Entity, 0, len(zones))
	for _, zone := range zones {
		entities = append(entities, model.Entity{
			ID:       "nogo:" + slugify(zone.Name),
			Layer:    model.LayerNoGo,
			Kind:     model.KindNoGo,
			Label:    zone.Name,
			Detail:   zone.Reason,
			Lat:      zone.Lat,
			Lon:      zone.Lon,
			Severity: 2,
			Meta: map[string]string{
				"reason": zone.Reason,
				"radius": fmt.Sprintf("%.0f", zone.RadiusKM),
			},
		})
	}
	return entities, nil
}

// slugify makes a stable, readable identifier fragment. IDs are cached on disk,
// so changing this algorithm would invalidate every stored entity ID; treat it
// as part of the on-disk schema.
func slugify(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))
	lastDash := true
	for _, char := range strings.ToLower(strings.TrimSpace(value)) {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			lastDash = false
		case char == ' ' || char == '-' || char == '_' || char == '/' || char == '.':
			if !lastDash {
				builder.WriteByte('-')
				lastDash = true
			}
		}
	}
	result := strings.Trim(builder.String(), "-")
	if result == "" {
		return "unknown"
	}
	return result
}
