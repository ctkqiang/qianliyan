package feeds

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/ctkqiang/qianliyan/internal/model"
)

func TestUnwrapPointShapes(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		lat  float64
		lon  float64
		ok   bool
	}{
		{"point", `[15.5, 20.25]`, 20.25, 15.5, true},
		{"ring", `[[15.5, 20.25],[16,21]]`, 20.25, 15.5, true},
		{"polygon", `[[[10,10],[20,10],[20,20],[10,20],[10,10]]]`, 15, 15, true},
		{"multipolygon", `[[[[10,10],[20,10],[20,20],[10,20],[10,10]]]]`, 15, 15, true},
		{"invalid", `["a","b"]`, 0, 0, false},
		{"empty", ``, 0, 0, false},
	}
	for _, tc := range cases {
		point, ok := unwrapPoint(json.RawMessage(tc.raw))
		if ok != tc.ok {
			t.Fatalf("%s: ok=%v, want %v", tc.name, ok, tc.ok)
		}
		if !ok {
			continue
		}
		if abs(point.Lat-tc.lat) > 0.01 || abs(point.Lon-tc.lon) > 0.01 {
			t.Fatalf("%s: point = %+v, want %.2f/%.2f", tc.name, point, tc.lat, tc.lon)
		}
	}
}

func TestParseAltitude(t *testing.T) {
	if got := parseAltitude(json.RawMessage(`34000`)); got != 34000 {
		t.Fatalf("numeric altitude = %v", got)
	}
	if got := parseAltitude(json.RawMessage(`"ground"`)); got != 0 {
		t.Fatalf("ground altitude = %v", got)
	}
	if got := parseAltitude(nil); got != 0 {
		t.Fatalf("empty altitude = %v", got)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Ukraine War":         "ukraine-war",
		"Diego Garcia (BIOT)": "diego-garcia-biot",
		"  A/B  Test  ":       "a-b-test",
		"":                    "unknown",
		"漢字":                  "unknown",
	}
	for input, want := range cases {
		if got := slugify(input); got != want {
			t.Fatalf("slugify(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestLooksMilitary(t *testing.T) {
	if !looksMilitary("RCH123", "") {
		t.Fatal("RCH callsign should classify as military")
	}
	if !looksMilitary("", "United States Air Force") {
		t.Fatal("USAF operator should classify as military")
	}
	if looksMilitary("UAL123", "United Airlines") {
		t.Fatal("civilian callsign misclassified")
	}
	if !looksMilitary("", "NATO") {
		t.Fatal("NATO operator should classify as military")
	}
}

func TestAircraftEntity(t *testing.T) {
	lat, lon, speed, track := 51.5, -0.12, 450.0, 90.0
	aircraft := adsbAircraft{
		Hex: "ABC123", Flight: "UAL123 ", Lat: &lat, Lon: &lon,
		AltBaro: json.RawMessage(`34000`), GS: &speed, Track: &track,
		Type: "B738", Reg: "N12345", OwnOp: "United Airlines",
	}
	entity, ok := aircraftEntity(aircraft, time.Now())
	if !ok {
		t.Fatal("aircraft rejected")
	}
	if entity.Label != "UAL123" || entity.ID != "icao:abc123" {
		t.Fatalf("unexpected identity: %+v", entity)
	}
	if entity.Severity != 1 {
		t.Fatalf("civilian severity = %d", entity.Severity)
	}
	if entity.Altitude != 34000 || entity.Speed != 450 || entity.Heading != 90 {
		t.Fatalf("unexpected telemetry: %+v", entity)
	}

	emergency := aircraft
	emergency.Emergency = "general"
	emergencyEntity, _ := aircraftEntity(emergency, time.Now())
	if emergencyEntity.Severity != 5 {
		t.Fatalf("emergency severity = %d, want 5", emergencyEntity.Severity)
	}

	military := aircraft
	military.Flight = "RCH456"
	military.DbFlags = 1
	militaryEntity, _ := aircraftEntity(military, time.Now())
	if militaryEntity.Severity != 3 {
		t.Fatalf("military severity = %d, want 3", militaryEntity.Severity)
	}
}

func TestDedupe(t *testing.T) {
	entities := []model.Entity{{ID: "a"}, {ID: "A"}, {ID: "b"}, {ID: ""}}
	kept := dedupe(entities)
	if len(kept) != 2 || kept[0].ID != "a" || kept[1].ID != "b" {
		t.Fatalf("dedupe = %+v", kept)
	}
}

func TestCapEntitiesKeepsCritical(t *testing.T) {
	entities := make([]model.Entity, 0, 100)
	for index := 0; index < 100; index++ {
		severity := 1
		if index == 50 {
			severity = 5
		}
		entities = append(entities, model.Entity{ID: fmt.Sprintf("id-%d", index), Severity: severity})
	}
	capped := capEntities(entities, 10)
	if len(capped) != 10 {
		t.Fatalf("capped length = %d", len(capped))
	}
	found := false
	for _, entity := range capped {
		if entity.Severity == 5 {
			found = true
		}
	}
	if !found {
		t.Fatal("capEntities dropped the critical item")
	}
}

func TestOrbitClass(t *testing.T) {
	cases := map[string]struct {
		alt, period float64
	}{
		"LEO": {420, 93},
		"MEO": {20200, 718},
		"GEO": {35786, 1436},
		"HEO": {39000, 718},
	}
	for want, tc := range cases {
		if got := orbitClass(tc.alt, tc.period); got != want {
			t.Fatalf("orbitClass(%.0f,%.0f) = %s, want %s", tc.alt, tc.period, got, want)
		}
	}
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
