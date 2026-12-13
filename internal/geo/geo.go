// Package geo holds everything that turns coordinates into pixels and orbits:
// spherical math, orthographic projection, geohash, and TLE propagation.
//
// It has no network or terminal dependencies, which is what makes the renderer
// unit-testable without a TTY or a live feed.
package geo

import (
	"math"
	"strings"

	"github.com/ctkqiang/qianliyan/internal/model"
)

const (
	EarthRadiusKM = 6371.0088
	DegToRad      = math.Pi / 180
	RadToDeg      = 180 / math.Pi
)

func Clamp(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// NormalizeLon wraps a longitude into [-180, 180).
func NormalizeLon(lon float64) float64 {
	for lon < -180 {
		lon += 360
	}
	for lon >= 180 {
		lon -= 360
	}
	return lon
}

// DistanceKM is the haversine great-circle distance.
func DistanceKM(a, b model.LatLon) float64 {
	lat1 := a.Lat * DegToRad
	lat2 := b.Lat * DegToRad
	dLat := (b.Lat - a.Lat) * DegToRad
	dLon := (b.Lon - a.Lon) * DegToRad

	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * EarthRadiusKM * math.Asin(math.Min(1, math.Sqrt(h)))
}

// Bearing returns the initial great-circle bearing in degrees true.
func Bearing(a, b model.LatLon) float64 {
	lat1 := a.Lat * DegToRad
	lat2 := b.Lat * DegToRad
	dLon := (b.Lon - a.Lon) * DegToRad

	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	return math.Mod(math.Atan2(y, x)*RadToDeg+360, 360)
}

// Destination is the point reached from start along a bearing for a distance.
func Destination(start model.LatLon, bearingDeg, distanceKM float64) model.LatLon {
	delta := distanceKM / EarthRadiusKM
	theta := bearingDeg * DegToRad
	lat1 := start.Lat * DegToRad
	lon1 := start.Lon * DegToRad

	lat2 := math.Asin(math.Sin(lat1)*math.Cos(delta) + math.Cos(lat1)*math.Sin(delta)*math.Cos(theta))
	lon2 := lon1 + math.Atan2(math.Sin(theta)*math.Sin(delta)*math.Cos(lat1),
		math.Cos(delta)-math.Sin(lat1)*math.Sin(lat2))

	return model.LatLon{
		Lat: geoClampLat(lat2 * RadToDeg),
		Lon: NormalizeLon(lon2 * RadToDeg),
	}
}

func geoClampLat(lat float64) float64 { return Clamp(lat, -89.9999, 89.9999) }

// Centroid returns the centre of a polygon's bounding box. A true area
// centroid is overkill for a marker on a terminal globe, and a vertex average
// is badly biased by rings with few vertices (a rectangle reduces to its
// corners). Longitudes are unwrapped relative to the first vertex so a polygon
// crossing the antimeridian does not collapse to the middle of the Pacific.
func Centroid(ring []model.LatLon) (model.LatLon, bool) {
	if len(ring) == 0 {
		return model.LatLon{}, false
	}
	referenceLon := ring[0].Lon
	minLat, maxLat := ring[0].Lat, ring[0].Lat
	minLon, maxLon := referenceLon, referenceLon

	for _, point := range ring[1:] {
		lon := point.Lon
		for lon-referenceLon > 180 {
			lon -= 360
		}
		for lon-referenceLon < -180 {
			lon += 360
		}
		if point.Lat < minLat {
			minLat = point.Lat
		}
		if point.Lat > maxLat {
			maxLat = point.Lat
		}
		if lon < minLon {
			minLon = lon
		}
		if lon > maxLon {
			maxLon = lon
		}
	}
	return model.LatLon{
		Lat: (minLat + maxLat) / 2,
		Lon: NormalizeLon((minLon + maxLon) / 2),
	}, true
}

// GeoHash encodes a coordinate at the requested precision (1..12). Precision 6
// is roughly a 1.2 km cell, which is what the HUD shows.
func GeoHash(point model.LatLon, precision int) string {
	const alphabet = "0123456789bcdefghjkmnpqrstuvwxyz"
	if precision < 1 {
		precision = 1
	}
	if precision > 12 {
		precision = 12
	}

	latLow, latHigh := -90.0, 90.0
	lonLow, lonHigh := -180.0, 180.0
	result := make([]byte, 0, precision)
	even := true
	bit := 0
	value := 0

	for len(result) < precision {
		value <<= 1
		if even {
			mid := (lonLow + lonHigh) / 2
			if point.Lon >= mid {
				value |= 1
				lonLow = mid
			} else {
				lonHigh = mid
			}
		} else {
			mid := (latLow + latHigh) / 2
			if point.Lat >= mid {
				value |= 1
				latLow = mid
			} else {
				latHigh = mid
			}
		}
		even = !even
		bit++
		if bit == 5 {
			result = append(result, alphabet[value])
			bit = 0
			value = 0
		}
	}
	return string(result)
}

// FormatLatLon renders "31.23°N 121.47°E" for panels.
func FormatLatLon(point model.LatLon) string {
	return FormatLat(point.Lat) + " " + FormatLon(point.Lon)
}

func FormatLat(lat float64) string {
	hemisphere := "N"
	if lat < 0 {
		hemisphere = "S"
		lat = -lat
	}
	return formatDMS(lat) + hemisphere
}

func FormatLon(lon float64) string {
	hemisphere := "E"
	if lon < 0 {
		hemisphere = "W"
		lon = -lon
	}
	return formatDMS(lon) + hemisphere
}

// formatDMS renders degrees/minutes with two decimal minutes: 31°14.10'.
func formatDMS(value float64) string {
	degrees := math.Floor(value)
	minutes := (value - degrees) * 60
	return formatInt(int(degrees)) + "°" + formatFloat(minutes, 2) + "'"
}

func formatInt(value int) string {
	return itoa(value)
}

func formatFloat(value float64, precision int) string {
	return formatFixed(value, precision)
}

// BoundingBox returns the min/max of a ring.
func BoundingBox(ring []model.LatLon) (minLat, minLon, maxLat, maxLon float64) {
	if len(ring) == 0 {
		return
	}
	minLat, maxLat = ring[0].Lat, ring[0].Lat
	minLon, maxLon = ring[0].Lon, ring[0].Lon
	for _, point := range ring[1:] {
		minLat = math.Min(minLat, point.Lat)
		maxLat = math.Max(maxLat, point.Lat)
		minLon = math.Min(minLon, point.Lon)
		maxLon = math.Max(maxLon, point.Lon)
	}
	return
}

// Compass converts a heading into a 16-point compass label.
func Compass(heading float64) string {
	labels := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE",
		"S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	index := int(math.Mod(heading+11.25, 360) / 22.5)
	return labels[index%16]
}

// FormatLatLonCompact renders "24.00N 45.00E". The HUD prefers this over the
// degree-minute form because it is four characters shorter and easier to scan.
func FormatLatLonCompact(point model.LatLon) string {
	lat, lon := point.Lat, point.Lon
	ns, ew := "N", "E"
	if lat < 0 {
		ns = "S"
		lat = -lat
	}
	if lon < 0 {
		ew = "W"
		lon = -lon
	}
	return formatFixed(lat, 2) + ns + " " + formatFixed(lon, 2) + ew
}

// GridRef is the HUD's tactical grid cell: UTM zone + latitude band, followed
// by a geohash for precise reference. The band letter is the standard 8°
// latitude band; the hemisphere is implicit in the band, so repeating it would
// produce the confusing "RN 38" form.
func GridRef(point model.LatLon) string {
	zone := int((point.Lon+180)/6) + 1
	if zone > 60 {
		zone = 60
	}
	bands := "CDEFGHJKLMNPQRSTUVWX"
	index := int((point.Lat + 80) / 8)
	if index < 0 {
		index = 0
	}
	if index >= len(bands) {
		index = len(bands) - 1
	}
	return itoa(zone) + string(bands[index]) + " " + strings.ToUpper(GeoHash(point, 6))
}
