package tests

import (
	"testing"

	"github.com/ctkqiang/qianliyan/internal/data"
)

func TestLandMaskKnownPoints(t *testing.T) {
	cases := []struct {
		name string
		lat  float64
		lon  float64
		land bool
	}{
		{"Sahara", 25, 10, true},
		{"Pacific", 0, -150, false},
		{"Amazon", -3, -60, true},
		{"North Atlantic", 40, -30, false},
		{"London", 51.5, -0.12, true},
		{"Cairo", 30, 31, true},
		{"Australia", -25, 135, true},
		{"Siberia", 62, 100, true},
		{"Greenland", 72, -40, true},
		{"Antarctica", -80, 0, true},
		{"Indian Ocean", -20, 80, false},
		{"South China Sea", 15, 115, false},
	}
	for _, tc := range cases {
		if got := data.IsLand(tc.lat, tc.lon); got != tc.land {
			t.Errorf("%s (%.1f,%.1f): IsLand=%v, want %v", tc.name, tc.lat, tc.lon, got, tc.land)
		}
	}
}

func TestLandMaskCoverage(t *testing.T) {
	if len(data.WorldMask) != (data.MaskWidth*data.MaskHeight+7)/8 {
		t.Fatalf("mask length = %d, want %d", len(data.WorldMask), (data.MaskWidth*data.MaskHeight+7)/8)
	}
	fraction := data.LandFraction()
	if fraction < 0.25 || fraction > 0.38 {
		t.Fatalf("land fraction = %.3f, want 0.25..0.38", fraction)
	}
}

func TestLandMaskWrapsLongitude(t *testing.T) {
	if data.IsLand(0, 190) != data.IsLand(0, -170) {
		t.Fatal("longitude wrapping is inconsistent")
	}
}
