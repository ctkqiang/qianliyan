package geo

import (
	"math"

	"github.com/ctkqiang/qianliyan/internal/model"
)

// Orthographic projection. The camera sits above (lat0, lon0) looking at the
// Earth's centre. Normalised screen coordinates are in [-1, 1] with +y up; the
// renderer applies the terminal's 2:1 cell aspect and the viewport radius.
//
// Orthographic (rather than equirectangular) is what makes a block of text read
// as a globe, and its inverse is closed-form: no iteration in the render loop.

// Project returns the screen position on the unit globe, depth toward the
// camera, and whether the point is on the near hemisphere. Zoom is applied by
// the renderer, which scales the unit coordinate by the globe's screen radius.
func Project(view model.View, point model.LatLon) (sx, sy, depth float64, visible bool) {
	lat0 := view.Lat * DegToRad
	lon0 := view.Lon * DegToRad
	lat := point.Lat * DegToRad
	lon := point.Lon * DegToRad

	cosLat := math.Cos(lat)
	px := cosLat * math.Cos(lon)
	py := cosLat * math.Sin(lon)
	pz := math.Sin(lat)

	cosLat0 := math.Cos(lat0)
	sinLat0 := math.Sin(lat0)
	cosLon0 := math.Cos(lon0)
	sinLon0 := math.Sin(lon0)

	fx := cosLat0 * cosLon0
	fy := cosLat0 * sinLon0
	fz := sinLat0

	rx := -sinLon0
	ry := cosLon0

	ux := -sinLat0 * cosLon0
	uy := -sinLat0 * sinLon0
	uz := cosLat0

	sx = px*rx + py*ry
	sy = px*ux + py*uy + pz*uz
	depth = px*fx + py*fy + pz*fz

	visible = depth > 0
	return sx, sy, depth, visible
}

// Unproject maps a point from the unit globe back to a coordinate.
func Unproject(view model.View, sx, sy float64) (model.LatLon, bool) {
	radiusSquared := sx*sx + sy*sy
	if radiusSquared > 1 {
		return model.LatLon{}, false
	}
	depth := math.Sqrt(1 - radiusSquared)

	lat0 := view.Lat * DegToRad
	lon0 := view.Lon * DegToRad
	cosLat0 := math.Cos(lat0)
	sinLat0 := math.Sin(lat0)
	cosLon0 := math.Cos(lon0)
	sinLon0 := math.Sin(lon0)

	fx := cosLat0 * cosLon0
	fy := cosLat0 * sinLon0
	fz := sinLat0
	rx := -sinLon0
	ry := cosLon0
	ux := -sinLat0 * cosLon0
	uy := -sinLat0 * sinLon0
	uz := cosLat0

	px := sx*rx + sy*ux + depth*fx
	py := sx*ry + sy*uy + depth*fy
	pz := sy*uz + depth*fz

	lat := math.Asin(Clamp(pz, -1, 1)) * RadToDeg
	lon := NormalizeLon(math.Atan2(py, px) * RadToDeg)
	return model.LatLon{Lat: lat, Lon: lon}, true
}

// ScreenRadius returns the globe radius in terminal cells. Rows are twice as
// tall as columns, so a circle needs a row radius half its column radius.
func ScreenRadius(width, height int) (radiusCols, radiusRows int) {
	radiusCols = width / 2
	if height < radiusCols {
		radiusCols = height
	}
	if radiusCols < 4 {
		radiusCols = 4
	}
	radiusRows = radiusCols / 2
	if radiusRows < 2 {
		radiusRows = 2
	}
	return radiusCols, radiusRows
}

// Limb returns the angular radius captured by a zoom level.
func Limb(zoom float64) float64 {
	if zoom < 1 {
		zoom = 1
	}
	return math.Asin(Clamp(1/zoom, 0, 1)) * RadToDeg
}

// AngularStep returns the angular size of one terminal cell at a zoom level.
// The HUD uses it to choose a sensible graticule spacing.
func AngularStep(zoom float64, radiusCols int) float64 {
	if radiusCols < 1 {
		return 1
	}
	return 2 * Limb(zoom) / float64(radiusCols)
}
