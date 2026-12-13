// Command gencatalog builds the compact embedded reference catalogs from the
// upstream open datasets. The generated JSON is committed so builds stay
// hermetic and CI never depends on a third-party download.
//
//	make data-inputs   # fetch ports/cctv/airports into .cache/
//	go run ./tools/gencatalog -dir .cache -out internal/data/catalogs
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type portSource struct {
	Ports []struct {
		Name    string  `json:"name"`
		Country string  `json:"country"`
		Lat     float64 `json:"lat"`
		Lon     float64 `json:"lon"`
		Size    string  `json:"portSize"`
		Type    string  `json:"portType"`
	} `json:"ports"`
}

type cameraSource struct {
	Feeds []struct {
		ID         string  `json:"id"`
		Name       string  `json:"name"`
		City       string  `json:"city"`
		Provider   string  `json:"provider"`
		Lat        float64 `json:"lat"`
		Lng        float64 `json:"lng"`
		URL        string  `json:"url"`
		DetailsURL string  `json:"detailsUrl"`
		VideoURL   string  `json:"videoUrl"`
		MediaType  string  `json:"mediaType"`
		Verified   bool    `json:"continuousLive"`
		Status     string  `json:"verificationStatus"`
	} `json:"feeds"`
}

type portOut struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Size    string  `json:"size,omitempty"`
	Type    string  `json:"type,omitempty"`
}

type cameraOut struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	City     string  `json:"city,omitempty"`
	Provider string  `json:"provider,omitempty"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	URL      string  `json:"url,omitempty"`
	Live     bool    `json:"live,omitempty"`
}

type airportOut struct {
	Name    string  `json:"name"`
	IATA    string  `json:"iata"`
	City    string  `json:"city,omitempty"`
	Country string  `json:"country,omitempty"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

func main() {
	dir := flag.String("dir", ".cache", "directory with upstream datasets")
	out := flag.String("out", "internal/data/catalogs", "output directory")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fatal(err)
	}

	ports := 0
	portPath := filepath.Join(*dir, "maritime-ports.json")
	if _, err := os.Stat(portPath); err == nil {
		built, err := buildPorts(portPath)
		if err != nil {
			fatal(err)
		}
		writeJSON(filepath.Join(*out, "ports.json"), built)
		ports = len(built)
	} else {
		fmt.Printf("ports: skipped (%s not found)\n", portPath)
	}

	cameras := 0
	cameraPath := filepath.Join(*dir, "cctv-verified.json")
	if _, err := os.Stat(cameraPath); err == nil {
		built, err := buildCameras(cameraPath)
		if err != nil {
			fatal(err)
		}
		writeJSON(filepath.Join(*out, "cctv.json"), built)
		cameras = len(built)
	} else {
		fmt.Printf("cameras: skipped (%s not found)\n", cameraPath)
	}

	airports, err := buildAirports(filepath.Join(*dir, "airports.csv"))
	if err != nil {
		fatal(err)
	}
	writeJSON(filepath.Join(*out, "airports.json"), airports)

	fmt.Printf("ports=%d cameras=%d airports=%d\n", ports, cameras, len(airports))
}

func buildPorts(path string) ([]portOut, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var source portSource
	if err := json.Unmarshal(raw, &source); err != nil {
		return nil, err
	}

	// Keep medium/large ports and enforce a minimum geographic spacing so the
	// layer reads as a network rather than a cluster of dots on one coast.
	selected := make([]portOut, 0, 420)
	for _, port := range source.Ports {
		if port.Lat == 0 && port.Lon == 0 {
			continue
		}
		size := strings.ToLower(port.Size)
		if size != "large" && size != "medium" {
			continue
		}
		candidate := portOut{
			Name: port.Name, Country: port.Country, Lat: round(port.Lat, 3),
			Lon: round(port.Lon, 3), Size: port.Size, Type: port.Type,
		}
		if tooClose(selected, candidate.Lat, candidate.Lon, 1.2) {
			continue
		}
		selected = append(selected, candidate)
	}

	sort.Slice(selected, func(i, j int) bool {
		if selected[i].Country != selected[j].Country {
			return selected[i].Country < selected[j].Country
		}
		return selected[i].Name < selected[j].Name
	})
	if len(selected) > 420 {
		selected = selected[:420]
	}
	return selected, nil
}

func buildCameras(path string) ([]cameraOut, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var source cameraSource
	if err := json.Unmarshal(raw, &source); err != nil {
		return nil, err
	}

	type providerCount struct {
		total int
		seen  map[string]bool
	}
	providers := map[string]*providerCount{}
	selected := make([]cameraOut, 0, 240)

	// Iterate in a stable order (the manifest is already deterministic) and cap
	// per provider so no single municipal network floods the globe.
	for _, feed := range source.Feeds {
		if feed.Status != "verified" || feed.Lat == 0 || feed.Lng == 0 {
			continue
		}
		if feed.Name == "" {
			continue
		}
		counter := providers[feed.Provider]
		if counter == nil {
			counter = &providerCount{seen: map[string]bool{}}
			providers[feed.Provider] = counter
		}
		if counter.total >= 60 {
			continue
		}
		cell := fmt.Sprintf("%.1f,%.1f", feed.Lat, feed.Lng)
		if counter.seen[cell] {
			continue
		}
		counter.seen[cell] = true
		counter.total++

		link := feed.DetailsURL
		if link == "" {
			link = feed.URL
		}
		selected = append(selected, cameraOut{
			ID: feed.ID, Name: truncate(feed.Name, 70), City: feed.City,
			Provider: feed.Provider, Lat: round(feed.Lat, 4), Lon: round(feed.Lng, 4),
			URL: link, Live: feed.Verified,
		})
		if len(selected) >= 240 {
			break
		}
	}
	return selected, nil
}

func buildAirports(path string) ([]airportOut, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(records) < 2 {
		return nil, fmt.Errorf("airports csv is empty")
	}
	header := map[string]int{}
	for index, name := range records[0] {
		header[strings.TrimSpace(name)] = index
	}

	get := func(row []string, key string) string {
		index, ok := header[key]
		if !ok || index >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[index])
	}

	selected := make([]airportOut, 0, 900)
	for _, row := range records[1:] {
		if get(row, "type") != "large_airport" {
			continue
		}
		iata := get(row, "iata_code")
		if iata == "" {
			continue
		}
		lat, errLat := strconv.ParseFloat(get(row, "latitude_deg"), 64)
		lon, errLon := strconv.ParseFloat(get(row, "longitude_deg"), 64)
		if errLat != nil || errLon != nil {
			continue
		}
		selected = append(selected, airportOut{
			Name:    get(row, "name"),
			IATA:    iata,
			City:    get(row, "municipality"),
			Country: get(row, "iso_country"),
			Lat:     round(lat, 3),
			Lon:     round(lon, 3),
		})
	}

	sort.Slice(selected, func(i, j int) bool { return selected[i].IATA < selected[j].IATA })
	return selected, nil
}

func tooClose(existing []portOut, lat, lon, minDegrees float64) bool {
	for _, item := range existing {
		if math.Abs(item.Lat-lat) < minDegrees && math.Abs(item.Lon-lon) < minDegrees {
			return true
		}
	}
	return false
}

func writeJSON(path string, value any) {
	encoded, err := json.MarshalIndent(value, "", " ")
	if err != nil {
		fatal(err)
	}
	if err := os.WriteFile(path, append(encoded, '\n'), 0o644); err != nil {
		fatal(err)
	}
}

func round(value float64, places int) float64 {
	factor := math.Pow(10, float64(places))
	return math.Round(value*factor) / factor
}

func truncate(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit-1] + "…"
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gencatalog:", err)
	os.Exit(1)
}
