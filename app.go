package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/samuel-poirier/flight-lookup/internal/adsbdb"
	"github.com/samuel-poirier/flight-lookup/internal/airplanes"
	"github.com/samuel-poirier/flight-lookup/internal/board"
	"github.com/samuel-poirier/flight-lookup/internal/geo"
	"github.com/samuel-poirier/flight-lookup/internal/settings"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// App is the Wails service bound to the dashboard UI.
type App struct {
	mu      sync.Mutex
	cfg     settings.Settings
	path    string
	builder *board.Builder
	locator *geo.Locator
	last    board.Snapshot
	quitter func()
}

// State is the UI bootstrap payload.
type State struct {
	Settings     settings.Settings `json:"settings"`
	NeedLocation bool              `json:"need_location"`
}

func newApp() (*App, error) {
	path, err := settings.Path()
	if err != nil {
		return nil, err
	}
	cfg, err := settings.Load(path)
	if err != nil {
		cfg = settings.Default()
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	routes := adsbdb.New()
	routes.CachePath = filepath.Join(cacheDir, "flight-lookup", "routes.json")
	return &App{
		cfg:     cfg,
		path:    path,
		locator: geo.NewLocator(),
		builder: &board.Builder{
			Nearby: airplanes.New(),
			Routes: routes,
		},
	}, nil
}

// GetState returns saved settings and whether the startup screen is needed.
func (a *App) GetState() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return State{Settings: a.cfg, NeedLocation: !a.cfg.LocationSet}
}

// DetectLocation uses ipwho.is. On failure the UI falls back to manual entry.
func (a *App) DetectLocation() (geo.Place, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.locator.Detect(ctx)
}

// GeocodeCity resolves a city name with Open-Meteo.
func (a *App) GeocodeCity(city string) (geo.Place, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.locator.GeocodeCity(ctx, city)
}

// SaveLocation stores coordinates, a label, and radius, then returns settings.
func (a *App) SaveLocation(lat, lon float64, label string, radiusNM int) (settings.Settings, error) {
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return settings.Settings{}, fmt.Errorf("coordinates out of range")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.LocationSet = true
	a.cfg.Lat = lat
	a.cfg.Lon = lon
	a.cfg.Label = strings.TrimSpace(label)
	if a.cfg.Label == "" {
		a.cfg.Label = fmt.Sprintf("%.4f, %.4f", lat, lon)
	}
	a.cfg.RadiusNM = radiusNM
	a.cfg = a.cfg.Normalized()
	if err := settings.Save(a.path, a.cfg); err != nil {
		return settings.Settings{}, err
	}
	return a.cfg, nil
}

// UpdateSettings changes radius, units, or refresh interval.
func (a *App) UpdateSettings(radiusNM int, units string, refreshS int) (settings.Settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.RadiusNM = radiusNM
	a.cfg.Units = units
	a.cfg.RefreshS = refreshS
	a.cfg = a.cfg.Normalized()
	if err := settings.Save(a.path, a.cfg); err != nil {
		return settings.Settings{}, err
	}
	return a.cfg, nil
}

// RefreshBoard fetches overhead flights. Errors keep the last good snapshot.
func (a *App) RefreshBoard() board.Snapshot {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	if !cfg.LocationSet {
		return board.Snapshot{Error: "location is not set"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	snap := a.builder.Refresh(ctx, cfg)
	a.mu.Lock()
	a.last = snap
	a.mu.Unlock()
	return snap
}

// Quit exits the application cleanly.
func (a *App) Quit() {
	if a.quitter != nil {
		a.quitter()
		return
	}
	if app := application.Get(); app != nil {
		app.Quit()
	}
}
