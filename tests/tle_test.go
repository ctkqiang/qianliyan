package tests

import (
	"math"
	"testing"
	"time"

	"github.com/ctkqiang/qianliyan/internal/geo"
)

// A real ISS element set. Keeping a fixture instead of hitting CelesTrak makes
// the propagation test hermetic and CI-safe.
const issTLE = `ISS (ZARYA)
1 25544U 98067A   26346.22693184  .00006988  00000+0  13096-3 0  9998
2 25544  51.6310 138.9448 0007185 120.7642 239.4055 15.49846382599357
`

func TestParseISS(t *testing.T) {
	sets := geo.ParseTLEs(issTLE)
	if len(sets) != 1 {
		t.Fatalf("parsed %d TLEs, want 1", len(sets))
	}
	set := sets[0]
	if set.NoradID != 25544 {
		t.Fatalf("NORAD = %d", set.NoradID)
	}
	if math.Abs(set.Inclination-51.631) > 0.001 {
		t.Fatalf("inclination = %.4f", set.Inclination)
	}
	if math.Abs(set.Eccentricity-0.0007185) > 1e-9 {
		t.Fatalf("eccentricity = %.8f", set.Eccentricity)
	}
	if set.Epoch.Year() != 2026 {
		t.Fatalf("epoch year = %d", set.Epoch.Year())
	}
	if set.MeanMotion < 15.4 || set.MeanMotion > 15.6 {
		t.Fatalf("mean motion = %.6f", set.MeanMotion)
	}
}

func TestPropagateISS(t *testing.T) {
	set := geo.ParseTLEs(issTLE)[0]
	sub, ok := set.Propagate(set.Epoch)
	if !ok {
		t.Fatal("propagation failed at epoch")
	}
	if sub.Altitude < 300 || sub.Altitude > 500 {
		t.Fatalf("ISS altitude = %.1f km, want 300..500", sub.Altitude)
	}
	if math.Abs(sub.Position.Lat) > set.Inclination+1 {
		t.Fatalf("latitude %.2f exceeds inclination %.2f", sub.Position.Lat, set.Inclination)
	}
	if sub.Position.Lon < -180 || sub.Position.Lon >= 180 {
		t.Fatalf("longitude out of range: %.2f", sub.Position.Lon)
	}

	later, ok := set.Propagate(set.Epoch.Add(45 * time.Minute))
	if !ok {
		t.Fatal("propagation failed after 45 minutes")
	}
	if later.Altitude < 300 || later.Altitude > 500 {
		t.Fatalf("altitude drifted to %.1f km", later.Altitude)
	}
	if later.Position.Lat == sub.Position.Lat && later.Position.Lon == sub.Position.Lon {
		t.Fatal("subpoint did not move after 45 minutes")
	}
}

func TestGroundTrack(t *testing.T) {
	set := geo.ParseTLEs(issTLE)[0]
	track := set.GroundTrack(set.Epoch, 90, 30)
	if len(track) < 100 {
		t.Fatalf("ground track has %d points", len(track))
	}
	for _, point := range track {
		if point.Lat < -90 || point.Lat > 90 {
			t.Fatalf("track latitude out of range: %+v", point)
		}
	}
}

func TestParseTLEsSkipsNoise(t *testing.T) {
	raw := "# comment\n\n" + issTLE + "\nnot a tle\n"
	sets := geo.ParseTLEs(raw)
	if len(sets) != 1 {
		t.Fatalf("parsed %d TLEs with noise, want 1", len(sets))
	}
}

func TestParseTLERejectsGarbage(t *testing.T) {
	if _, err := geo.ParseTLE("bad", "1 short", "2 short"); err == nil {
		t.Fatal("expected an error for a short TLE")
	}
}

func TestGMST(t *testing.T) {
	// J2000.0 epoch: GMST is about 280.46°.
	j2000 := time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)
	got := geo.GMSTDegrees(j2000)
	if math.Abs(got-280.46) > 0.5 {
		t.Fatalf("GMST at J2000 = %.2f, want ~280.46", got)
	}
}
