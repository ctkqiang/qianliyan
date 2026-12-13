// Command genmask rasterises Natural Earth land polygons into the packed
// bitmask embedded by internal/data. Run it with `make data` after changing the
// source file or resolution:
//
//	go run ./tools/genmask -in /tmp/ne_110m_land.geojson -out internal/data/worldmask.bin
//
// The mask is 0.5° per cell (720×360). That is 32,400 bytes, small enough to
// embed and fine enough for a 200-column globe at 4× zoom.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sort"
)

const (
	maskWidth  = 720
	maskHeight = 360
	step       = 360.0 / maskWidth
)

type featureCollection struct {
	Features []struct {
		Geometry struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

func main() {
	input := flag.String("in", "", "Natural Earth land GeoJSON")
	output := flag.String("out", "internal/data/worldmask.bin", "packed bitmask output")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "genmask: -in is required")
		os.Exit(2)
	}

	raw, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "genmask: %v\n", err)
		os.Exit(1)
	}

	var collection featureCollection
	if err := json.Unmarshal(raw, &collection); err != nil {
		fmt.Fprintf(os.Stderr, "genmask: parse: %v\n", err)
		os.Exit(1)
	}

	mask := make([]byte, (maskWidth*maskHeight+7)/8)
	// Preserve original land coverage even where a polygon is a hole: painting
	// with even-odd on a per-feature basis is the correct semantics.
	for _, feature := range collection.Features {
		switch feature.Geometry.Type {
		case "Polygon":
			var rings [][][]float64
			if err := json.Unmarshal(feature.Geometry.Coordinates, &rings); err != nil {
				continue
			}
			paintPolygon(mask, rings)
		case "MultiPolygon":
			var polygons [][][][]float64
			if err := json.Unmarshal(feature.Geometry.Coordinates, &polygons); err != nil {
				continue
			}
			for _, rings := range polygons {
				paintPolygon(mask, rings)
			}
		}
	}

	if err := os.WriteFile(*output, mask, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "genmask: write: %v\n", err)
		os.Exit(1)
	}

	land := 0
	for index := 0; index < maskWidth*maskHeight; index++ {
		if mask[index/8]&(1<<(index%8)) != 0 {
			land++
		}
	}

	fmt.Printf("wrote %s  %dx%d  land %.2f%%  bytes %d\n",
		*output, maskWidth, maskHeight,
		100*float64(land)/float64(maskWidth*maskHeight), len(mask))

	// Header validation bytes are deliberately not embedded: the reader only
	// needs the dimensions from the compiled constants. Keeping the binary as
	// pure bits makes a future resolution change a one-line reader edit.
}

func paintPolygon(mask []byte, rings [][][]float64) {
	for y := 0; y < maskHeight; y++ {
		latitude := 90 - (float64(y)+0.5)*step
		edges := make([]float64, 0, 32)

		for _, ring := range rings {
			if len(ring) < 3 {
				continue
			}
			for index := 0; index < len(ring)-1; index++ {
				lon1, lat1 := ring[index][0], ring[index][1]
				lon2, lat2 := ring[index+1][0], ring[index+1][1]
				if (lat1 > latitude) == (lat2 > latitude) {
					continue
				}
				t := (latitude - lat1) / (lat2 - lat1)
				edges = append(edges, lon1+t*(lon2-lon1))
			}
		}

		if len(edges) < 2 {
			continue
		}
		sort.Float64s(edges)

		for index := 0; index+1 < len(edges); index += 2 {
			start := int(math.Ceil((edges[index]+180)/step - 0.5))
			end := int(math.Floor((edges[index+1]+180)/step - 0.5))
			if start < 0 {
				start = 0
			}
			if end >= maskWidth {
				end = maskWidth - 1
			}
			for x := start; x <= end; x++ {
				bit := y*maskWidth + x
				mask[bit/8] |= 1 << (bit % 8)
			}
		}
	}
}
