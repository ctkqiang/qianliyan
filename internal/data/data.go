// Package data only embeds assets: the world land mask and the compact
// reference catalogs. Keeping it separate from storage means go:embed never
// drags behaviour (and its imports) into the asset layer.
package data

import (
	"embed"
	"math"
)

// Mask geometry. 0.5° cells are the sweet spot: 32 KB packed, and still finer
// than one terminal cell at 4× zoom on a 200-column display.
const (
	MaskWidth  = 720
	MaskHeight = 360
	MaskStep   = 0.5
)

// WorldMask is one bit per 0.5° cell, row-major from 90°N, LSB first.
//
//go:embed worldmask.bin
var WorldMask []byte

// Catalogs contains ports.json, cctv.json, airports.json, bases.json,
// conflicts.json and nogozones.json.
//
//go:embed catalogs/*.json
var Catalogs embed.FS

// IsLand reports whether a coordinate falls on land in the packed mask.
// Points exactly on the antimeridian/poles are clamped into range.
func IsLand(lat, lon float64) bool {
	lat = clamp(lat, -89.999, 89.999)
	lon = normalizeLon(lon)

	x := int((lon + 180) / MaskStep)
	y := int((90 - lat) / MaskStep)
	if x < 0 {
		x = 0
	}
	if x >= MaskWidth {
		x = MaskWidth - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= MaskHeight {
		y = MaskHeight - 1
	}

	bit := y*MaskWidth + x
	if bit/8 >= len(WorldMask) {
		return false
	}
	return WorldMask[bit/8]&(1<<(bit%8)) != 0
}

// LandFraction reports the share of the grid marked as land. Used by the feed
// audit to prove the mask was generated correctly rather than silently empty.
func LandFraction() float64 {
	if len(WorldMask) == 0 {
		return 0
	}
	land := 0
	for index := 0; index < MaskWidth*MaskHeight; index++ {
		if WorldMask[index/8]&(1<<(index%8)) != 0 {
			land++
		}
	}
	return float64(land) / float64(MaskWidth*MaskHeight)
}

func clamp(value, low, high float64) float64 {
	return math.Max(low, math.Min(high, value))
}

func normalizeLon(lon float64) float64 {
	for lon < -180 {
		lon += 360
	}
	for lon >= 180 {
		lon -= 360
	}
	return lon
}
