package tests

import (
	"math"
	"strings"
	"testing"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
)

func TestProjectionRoundTrip(t *testing.T) {
	views := []model.View{
		{Lat: 20, Lon: 15, Zoom: 0.95},
		{Lat: -33, Lon: 151, Zoom: 1},
		{Lat: 60, Lon: -100, Zoom: 2.4},
		{Lat: 0, Lon: 180, Zoom: 1.8},
	}
	points := []model.LatLon{
		{Lat: 0, Lon: 0},
		{Lat: 51.5, Lon: -0.12},
		{Lat: -33.9, Lon: 151.2},
		{Lat: 60, Lon: 30},
		{Lat: -70, Lon: -60},
	}

	for _, view := range views {
		for _, point := range points {
			sx, sy, depth, visible := geo.Project(view, point)
			if !visible {
				continue
			}
			if depth <= 0 {
				t.Fatalf("visible point has non-positive depth: %+v from %+v", point, view)
			}
			recovered, ok := geo.Unproject(view, sx, sy)
			if !ok {
				t.Fatalf("unproject failed for visible point %+v from %+v", point, view)
			}
			if distance := geo.DistanceKM(point, recovered); distance > 0.5 {
				t.Fatalf("round trip error %.3f km for %+v from %+v (got %+v)", distance, point, view, recovered)
			}
		}
	}
}

func TestProjectionBacksideInvisible(t *testing.T) {
	view := model.View{Lat: 0, Lon: 0, Zoom: 1}
	_, _, depth, visible := geo.Project(view, model.LatLon{Lat: 0, Lon: 180})
	if visible || depth > 0 {
		t.Fatalf("antipode should be behind the globe: visible=%v depth=%.2f", visible, depth)
	}
}

func TestProjectionZoomViewport(t *testing.T) {
	view := model.View{Lat: 0, Lon: 0, Zoom: 2}
	sx, sy, _, visible := geo.Project(view, model.LatLon{Lat: 0, Lon: 80})
	if !visible {
		t.Fatal("80E is on the near hemisphere")
	}
	if math.Hypot(sx*view.Zoom, sy*view.Zoom) <= 1 {
		t.Fatal("80E should fall outside a 2x viewport centred at 0E")
	}
	sx, sy, _, visible = geo.Project(view, model.LatLon{Lat: 0, Lon: 10})
	if !visible || math.Hypot(sx*view.Zoom, sy*view.Zoom) > 1 {
		t.Fatal("10E should be inside a 2x viewport centred at 0E")
	}
	if limb := geo.Limb(2); math.Abs(limb-30) > 0.1 {
		t.Fatalf("limb at 2x = %.2f, want 30", limb)
	}
}

func TestDistanceKnownRoutes(t *testing.T) {
	cases := []struct {
		a, b     model.LatLon
		min, max float64
	}{
		{model.LatLon{Lat: 51.5074, Lon: -0.1278}, model.LatLon{Lat: 40.7128, Lon: -74.0060}, 5500, 5620},
		{model.LatLon{Lat: 35.6762, Lon: 139.6503}, model.LatLon{Lat: 37.5665, Lon: 126.9780}, 1100, 1200},
		{model.LatLon{Lat: 0, Lon: 0}, model.LatLon{Lat: 0, Lon: 90}, 10000, 10020},
	}
	for _, tc := range cases {
		got := geo.DistanceKM(tc.a, tc.b)
		if got < tc.min || got > tc.max {
			t.Fatalf("distance %+v→%+v = %.1f km, want %.0f..%.0f", tc.a, tc.b, got, tc.min, tc.max)
		}
	}
}

func TestBearingCardinal(t *testing.T) {
	origin := model.LatLon{Lat: 0, Lon: 0}
	if bearing := geo.Bearing(origin, model.LatLon{Lat: 0, Lon: 90}); math.Abs(bearing-90) > 0.5 {
		t.Fatalf("east bearing = %.2f, want 90", bearing)
	}
	if bearing := geo.Bearing(origin, model.LatLon{Lat: 45, Lon: 0}); bearing > 0.5 && bearing < 359.5 {
		t.Fatalf("north bearing = %.2f, want 0", bearing)
	}
}

func TestGeoHashReference(t *testing.T) {
	const want = "u4pruydqqvj"
	got := geo.GeoHash(model.LatLon{Lat: 57.64911, Lon: 10.40744}, 11)
	if got != want {
		t.Fatalf("geohash = %q, want %q", got, want)
	}
}

func TestGridRefFormat(t *testing.T) {
	grid := geo.GridRef(model.LatLon{Lat: 20, Lon: 15})
	if !strings.HasPrefix(grid, "33Q ") {
		t.Fatalf("grid ref = %q, want prefix 33Q", grid)
	}
	if strings.Contains(grid, "NN") || strings.Contains(grid, "RN") {
		t.Fatalf("grid ref contains a duplicated hemisphere: %q", grid)
	}
}

func TestCompactCoordinateFormat(t *testing.T) {
	got := geo.FormatLatLonCompact(model.LatLon{Lat: -33.87, Lon: 151.21})
	if got != "33.87S 151.21E" {
		t.Fatalf("compact coordinates = %q", got)
	}
}

func TestDestinationsStayOnGlobe(t *testing.T) {
	start := model.LatLon{Lat: 80, Lon: 170}
	point := geo.Destination(start, 45, 5000)
	if point.Lat < -90 || point.Lat > 90 || point.Lon < -180 || point.Lon >= 180 {
		t.Fatalf("destination out of range: %+v", point)
	}
}
