package feeds

import (
	"encoding/json"

	"github.com/ctkqiang/qianliyan/internal/geo"
	"github.com/ctkqiang/qianliyan/internal/model"
)

// GeoJSON geometry is polymorphic: a point is [lon, lat], a polygon is
// [[[lon,lat],...]], and feeds are inconsistent about which they send for the
// same conceptual object (an alert can be a point or a polygon). unwrapPoint
// normalises all four shapes and returns a representative coordinate.
//
// The order of attempts matters: decode into the smallest type first, otherwise
// encoding/json happily accepts a nested array into []any and hides errors.

func unwrapPoint(raw json.RawMessage) (model.LatLon, bool) {
	if len(raw) == 0 {
		return model.LatLon{}, false
	}

	var point []float64
	if err := json.Unmarshal(raw, &point); err == nil && len(point) >= 2 {
		return validPoint(point[0], point[1])
	}

	var ring [][]float64
	if err := json.Unmarshal(raw, &ring); err == nil && len(ring) > 0 {
		return validPoint(ring[0][0], ring[0][1])
	}

	var polygon [][][]float64
	if err := json.Unmarshal(raw, &polygon); err == nil && len(polygon) > 0 && len(polygon[0]) > 0 {
		points := make([]model.LatLon, 0, len(polygon[0]))
		for _, coordinate := range polygon[0] {
			if len(coordinate) >= 2 {
				points = append(points, model.LatLon{Lat: coordinate[1], Lon: coordinate[0]})
			}
		}
		if centroid, ok := geo.Centroid(points); ok {
			return validPoint(centroid.Lon, centroid.Lat)
		}
	}

	var multiPolygon [][][][]float64
	if err := json.Unmarshal(raw, &multiPolygon); err == nil && len(multiPolygon) > 0 &&
		len(multiPolygon[0]) > 0 && len(multiPolygon[0][0]) > 0 {
		points := make([]model.LatLon, 0, len(multiPolygon[0][0]))
		for _, coordinate := range multiPolygon[0][0] {
			if len(coordinate) >= 2 {
				points = append(points, model.LatLon{Lat: coordinate[1], Lon: coordinate[0]})
			}
		}
		if centroid, ok := geo.Centroid(points); ok {
			return validPoint(centroid.Lon, centroid.Lat)
		}
	}

	return model.LatLon{}, false
}

func validPoint(lon, lat float64) (model.LatLon, bool) {
	point := model.LatLon{Lat: lat, Lon: geo.NormalizeLon(lon)}
	if !point.Valid() {
		return model.LatLon{}, false
	}
	return point, true
}
