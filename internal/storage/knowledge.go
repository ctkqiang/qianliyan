package storage

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ctkqiang/qianliyan/internal/data"
)

// Reference catalogs. These are slow-changing open datasets frozen into the
// binary so the console has global context even with no network. Every loader
// caches its result: the TUI re-renders at 10 FPS and must never re-read JSON.

type Port struct {
	Name    string  `json:"name"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Size    string  `json:"size,omitempty"`
	Type    string  `json:"type,omitempty"`
}

type Camera struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	City     string  `json:"city,omitempty"`
	Provider string  `json:"provider,omitempty"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	URL      string  `json:"url,omitempty"`
	Live     bool    `json:"live,omitempty"`
}

type Airport struct {
	Name    string  `json:"name"`
	IATA    string  `json:"iata"`
	City    string  `json:"city,omitempty"`
	Country string  `json:"country,omitempty"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

type Base struct {
	Name     string  `json:"name"`
	Country  string  `json:"country"`
	Operator string  `json:"operator"`
	Role     string  `json:"role"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

type Conflict struct {
	Name      string  `json:"name"`
	Parties   string  `json:"parties"`
	Since     string  `json:"since"`
	Intensity int     `json:"intensity"`
	Note      string  `json:"note"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
}

type NoGoZone struct {
	Name     string  `json:"name"`
	Reason   string  `json:"reason"`
	RadiusKM float64 `json:"radius_km"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

var (
	portsOnce     sync.Once
	portsData     []Port
	portsErr      error
	camerasOnce   sync.Once
	camerasData   []Camera
	camerasErr    error
	airportsOnce  sync.Once
	airportsData  []Airport
	airportsErr   error
	basesOnce     sync.Once
	basesData     []Base
	basesErr      error
	conflictsOnce sync.Once
	conflictsData []Conflict
	conflictsErr  error
	nogoOnce      sync.Once
	nogoData      []NoGoZone
	nogoErr       error
)

func load(name string, target any) error {
	raw, err := data.Catalogs.ReadFile("catalogs/" + name + ".json")
	if err != nil {
		return fmt.Errorf("embedded catalog %s: %w", name, err)
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("parse catalog %s: %w", name, err)
	}
	return nil
}

func LoadPorts() ([]Port, error) {
	portsOnce.Do(func() { portsErr = load("ports", &portsData) })
	return portsData, portsErr
}

func LoadCameras() ([]Camera, error) {
	camerasOnce.Do(func() { camerasErr = load("cctv", &camerasData) })
	return camerasData, camerasErr
}

func LoadAirports() ([]Airport, error) {
	airportsOnce.Do(func() { airportsErr = load("airports", &airportsData) })
	return airportsData, airportsErr
}

func LoadBases() ([]Base, error) {
	basesOnce.Do(func() { basesErr = load("bases", &basesData) })
	return basesData, basesErr
}

func LoadConflicts() ([]Conflict, error) {
	conflictsOnce.Do(func() { conflictsErr = load("conflicts", &conflictsData) })
	return conflictsData, conflictsErr
}

func LoadNoGoZones() ([]NoGoZone, error) {
	nogoOnce.Do(func() { nogoErr = load("nogozones", &nogoData) })
	return nogoData, nogoErr
}
