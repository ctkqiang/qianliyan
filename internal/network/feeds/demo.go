package feeds

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
	"github.com/ctkqiang/qianliyan/internal/storage"
)

// Demo data exists for three reasons: the `demo` command renders a deterministic
// frame for documentation and tests; `--demo` lets the console run with no
// network; and screenshots never have to depend on whether a public API was up.
//
// It is labelled DEMO everywhere it surfaces. Nothing here pretends to be live.

var demoAirlines = []string{
	"UAL", "DAL", "AAL", "SWA", "JBU", "ASA", "BAW", "AFR", "DLH", "KLM",
	"UAE", "QTR", "SIA", "QFA", "THY", "ANA", "JAL", "CPA", "ETD", "SVA",
	"RCH", "FORTE", "SAM", "CFC", "RRR",
}

var demoSatellites = []struct {
	Name     string
	Orbit    string
	Altitude float64
	Period   float64
	Severity int
}{
	{"ISS (ZARYA)", "LEO", 420, 92.9, 2},
	{"CSS (TIANHE)", "LEO", 385, 91.5, 2},
	{"HUBBLE", "LEO", 535, 95.1, 2},
	{"STARLINK-31234", "LEO", 550, 95.5, 1},
	{"STARLINK-31877", "LEO", 540, 95.3, 1},
	{"ONEWEB-0455", "LEO", 1200, 109.4, 1},
	{"IRIDIUM-133", "LEO", 780, 100.4, 1},
	{"NOAA-20", "LEO", 824, 101.4, 1},
	{"TERRA", "LEO", 705, 98.8, 1},
	{"AQUA", "LEO", 705, 98.8, 1},
	{"LANDSAT-9", "LEO", 705, 98.9, 1},
	{"SENTINEL-2A", "LEO", 786, 100.6, 1},
	{"METEOR-M2", "LEO", 825, 101.5, 1},
	{"X-37B (USA-326)", "LEO", 400, 92.4, 3},
	{"USA-326", "LEO", 430, 93.0, 3},
	{"GPS BIIR-2", "MEO", 20200, 718.0, 1},
	{"GPS BIII-1", "MEO", 20200, 718.0, 1},
	{"GLONASS-K1", "MEO", 19130, 675.7, 1},
	{"GALILEO-FOC", "MEO", 23222, 846.0, 1},
	{"BEIDOU-3", "GEO", 35786, 1436.1, 1},
	{"GOES-18", "GEO", 35786, 1436.1, 1},
	{"TDRS-12", "GEO", 35786, 1436.1, 1},
	{"MOLNIYA-3", "HEO", 39000, 718.0, 1},
	{"SES-17", "GEO", 35786, 1436.1, 1},
}

var demoQuakes = []struct {
	Place string
	Lat   float64
	Lon   float64
}{
	{"Off the coast of Honshu, Japan", 37.4, 142.1},
	{"Near the coast of Valparaiso, Chile", -33.0, -72.2},
	{"Banda Sea, Indonesia", -6.5, 130.2},
	{"Southern California", 34.1, -117.4},
	{"Andreanof Islands, Alaska", 51.6, -175.4},
	{"Eastern Turkey", 38.2, 38.4},
	{"Kermadec Islands, New Zealand", -30.2, -177.9},
	{"Mindanao, Philippines", 7.3, 126.6},
	{"Central Mid-Atlantic Ridge", 1.2, -24.3},
	{"Southern Iran", 28.4, 56.1},
	{"Oaxaca, Mexico", 16.2, -96.4},
	{"South of the Fiji Islands", -24.8, 179.4},
}

var demoHazards = []struct {
	Title    string
	Category string
	Lat      float64
	Lon      float64
	Severity int
}{
	{"Wildfire complex — Northern California", "Wildfires", 39.8, -121.4, 3},
	{"Tropical storm — Bay of Bengal", "Severe Storms", 18.2, 88.9, 4},
	{"Volcanic activity — Reykjanes Peninsula", "Volcanoes", 63.9, -22.4, 4},
	{"Flooding — Indus River basin", "Floods", 27.7, 68.9, 3},
	{"Drought — Horn of Africa", "Drought", 7.5, 44.2, 2},
	{"Wildfire — Amazonas", "Wildfires", -5.2, -62.8, 3},
	{"Cyclone — Coral Sea", "Severe Storms", -18.4, 154.2, 4},
	{"Dust storm — Sahara", "Dust and Haze", 24.0, 8.0, 2},
}

var demoAlerts = []struct {
	Event string
	Area  string
	Lat   float64
	Lon   float64
	Sev   int
}{
	{"Severe Thunderstorm Warning", "Central Oklahoma", 35.5, -97.5, 4},
	{"Flash Flood Warning", "Harris County, TX", 29.8, -95.4, 4},
	{"Extreme Heat Warning", "Phoenix metro, AZ", 33.4, -112.1, 4},
	{"Winter Storm Warning", "Sierra Nevada, CA", 39.2, -120.3, 4},
	{"Tornado Warning", "Jefferson County, AL", 33.5, -86.8, 5},
	{"Coastal Flood Advisory", "Miami-Dade, FL", 25.8, -80.2, 3},
	{"Red Flag Warning", "Eastern Washington", 47.4, -119.5, 4},
	{"Hurricane Watch", "Coastal Louisiana", 29.3, -90.1, 5},
}

// Demo returns a deterministic synthetic layer. Callers must label it DEMO.
func Demo(layer model.LayerID, seed int64) ([]model.Entity, error) {
	if seed == 0 {
		seed = 1
	}
	rng := rand.New(rand.NewSource(seed))
	now := time.Now().UTC()

	switch layer {
	case model.LayerAircraft:
		return demoAircraft(rng, now), nil
	case model.LayerSatellites:
		return demoSatelliteEntities(rng, now), nil
	case model.LayerSeismic:
		return demoSeismic(rng, now), nil
	case model.LayerHazards:
		return demoHazardEntities(rng, now), nil
	case model.LayerWeather:
		return demoWeatherEntities(rng, now), nil
	case model.LayerPorts, model.LayerAirports, model.LayerCCTV:
		entities, err := staticByLayer(layer)
		if err != nil {
			return nil, err
		}
		return sampleEntities(entities, 3), nil
	default:
		return staticByLayer(layer)
	}
}

func demoAircraft(rng *rand.Rand, now time.Time) []model.Entity {
	airports, err := storage.LoadAirports()
	if err != nil || len(airports) == 0 {
		return nil
	}
	entities := make([]model.Entity, 0, 90)
	for index := 0; index < 90; index++ {
		airport := airports[rng.Intn(len(airports))]
		point := model.LatLon{
			Lat: geo.Clamp(airport.Lat+(rng.Float64()-0.5)*5, -80, 80),
			Lon: geo.NormalizeLon(airport.Lon + (rng.Float64()-0.5)*7),
		}
		airline := demoAirlines[rng.Intn(len(demoAirlines))]
		callsign := fmt.Sprintf("%s%d", airline, 100+rng.Intn(8900))
		altitude := 3000 + rng.Float64()*9000
		speed := 300 + rng.Float64()*220
		military := airline == "RCH" || airline == "FORTE" || airline == "SAM" || airline == "CFC" || airline == "RRR"
		severity := 1
		detail := fmt.Sprintf("%s · %s", geo.FormatAltitude(altitude), geo.FormatSpeed(speed))
		meta := map[string]string{"src": "DEMO", "mil": "0"}
		if military {
			severity = 3
			detail = "MIL · " + detail
			meta["mil"] = "1"
		}
		entities = append(entities, model.Entity{
			ID: fmt.Sprintf("demo-air-%03d", index), Layer: model.LayerAircraft, Kind: model.KindAircraft,
			Label: callsign, Detail: detail, Lat: point.Lat, Lon: point.Lon,
			Altitude: altitude, Speed: speed, Heading: rng.Float64() * 360,
			Severity: severity, Updated: now.Add(-time.Duration(rng.Intn(240)) * time.Second), Meta: meta,
		})
	}
	return entities
}

func demoSatelliteEntities(rng *rand.Rand, now time.Time) []model.Entity {
	entities := make([]model.Entity, 0, len(demoSatellites))
	for index, satellite := range demoSatellites {
		latitude := (rng.Float64()*2 - 1) * 62
		longitude := geo.NormalizeLon(rng.Float64()*360 - 180)
		entities = append(entities, model.Entity{
			ID: fmt.Sprintf("demo-sat-%02d", index), Layer: model.LayerSatellites, Kind: model.KindSatellite,
			Label:  satellite.Name,
			Detail: fmt.Sprintf("%s · %.0f km · %.1f min", satellite.Orbit, satellite.Altitude, satellite.Period),
			Lat:    latitude, Lon: longitude, Altitude: satellite.Altitude * 1000,
			Speed: 27000, Severity: satellite.Severity, Updated: now,
			Meta: map[string]string{"orbit": satellite.Orbit, "source": "DEMO"},
		})
	}
	return entities
}

func demoSeismic(rng *rand.Rand, now time.Time) []model.Entity {
	entities := make([]model.Entity, 0, len(demoQuakes))
	for index, quake := range demoQuakes {
		magnitude := 2.5 + rng.Float64()*4.0
		severity := 2
		switch {
		case magnitude >= 6:
			severity = 5
		case magnitude >= 5:
			severity = 4
		case magnitude >= 4:
			severity = 3
		}
		depth := 5 + rng.Float64()*45
		entities = append(entities, model.Entity{
			ID: fmt.Sprintf("demo-quake-%02d", index), Layer: model.LayerSeismic, Kind: model.KindQuake,
			Label: quake.Place, Detail: fmt.Sprintf("M%.1f · %.0f km deep", magnitude, depth),
			Lat: quake.Lat + (rng.Float64()-0.5)*2, Lon: geo.NormalizeLon(quake.Lon + (rng.Float64()-0.5)*2),
			Magnitude: magnitude, Severity: severity,
			Updated: now.Add(-time.Duration(rng.Intn(18)) * time.Hour),
			Meta:    map[string]string{"depth": fmt.Sprintf("%.0f km", depth), "source": "DEMO"},
		})
	}
	return entities
}

func demoHazardEntities(rng *rand.Rand, now time.Time) []model.Entity {
	entities := make([]model.Entity, 0, len(demoHazards))
	for index, hazard := range demoHazards {
		entities = append(entities, model.Entity{
			ID: fmt.Sprintf("demo-hazard-%02d", index), Layer: model.LayerHazards, Kind: model.KindHazard,
			Label: hazard.Title, Detail: hazard.Category,
			Lat: hazard.Lat, Lon: hazard.Lon, Severity: hazard.Severity,
			Updated: now.Add(-time.Duration(rng.Intn(48)) * time.Hour),
			Meta:    map[string]string{"category": hazard.Category, "source": "DEMO"},
		})
	}
	return entities
}

func demoWeatherEntities(rng *rand.Rand, now time.Time) []model.Entity {
	entities := make([]model.Entity, 0, len(demoAlerts))
	for index, alert := range demoAlerts {
		entities = append(entities, model.Entity{
			ID: fmt.Sprintf("demo-wx-%02d", index), Layer: model.LayerWeather, Kind: model.KindAlert,
			Label: alert.Event, Detail: alert.Area,
			Lat: alert.Lat, Lon: alert.Lon, Severity: alert.Sev,
			Updated: now.Add(-time.Duration(rng.Intn(6)) * time.Hour),
			Meta:    map[string]string{"area": alert.Area, "source": "DEMO"},
		})
	}
	return entities
}

func staticByLayer(layer model.LayerID) ([]model.Entity, error) {
	fetcher, ok := ByLayer(layer)
	if !ok {
		return nil, fmt.Errorf("unknown layer %s", layer)
	}
	if fetcher.Live {
		return nil, fmt.Errorf("layer %s has no static catalog", layer)
	}
	return fetcher.Fetch(context.Background(), nil)
}

func sampleEntities(entities []model.Entity, every int) []model.Entity {
	if every <= 1 || len(entities) == 0 {
		return entities
	}
	sampled := make([]model.Entity, 0, len(entities)/every+1)
	for index := 0; index < len(entities); index += every {
		sampled = append(sampled, entities[index])
	}
	return sampled
}
