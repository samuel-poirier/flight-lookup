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
	"github.com/samuel-poirier/flight-lookup/internal/board"
	"github.com/samuel-poirier/flight-lookup/internal/geo"
	"github.com/samuel-poirier/flight-lookup/internal/provider"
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
	Source       string            `json:"source"`
	SourceLabel  string            `json:"source_label"`
	KeySet       bool              `json:"key_set"`
	RefreshS     int               `json:"refresh_s"`
	CallsPerDay  int               `json:"calls_per_day"`
	LimitWarning string            `json:"limit_warning"`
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
	app := &App{
		cfg:     cfg,
		path:    path,
		locator: geo.NewLocator(),
		builder: &board.Builder{Routes: routes},
	}
	app.applyProviderLocked()
	return app, nil
}

func (a *App) applyProviderLocked() {
	choice := provider.Select(a.cfg.APIKey, a.cfg.RefreshS)
	a.builder.Nearby = choice.Client
}

func (a *App) publicSettingsLocked() settings.Settings {
	out := a.cfg
	out.APIKey = ""
	choice := provider.Select(a.cfg.APIKey, a.cfg.RefreshS)
	out.RefreshS = choice.RefreshS
	return out
}

// GetState returns saved settings and whether the startup screen is needed.
func (a *App) GetState() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	choice := provider.Select(a.cfg.APIKey, a.cfg.RefreshS)
	return a.stateLocked(choice)
}

func (a *App) stateLocked(choice provider.Choice) State {
	return State{
		Settings:     a.publicSettingsLocked(),
		NeedLocation: !a.cfg.LocationSet,
		Source:       choice.Name,
		SourceLabel:  choice.Label,
		KeySet:       choice.Keyed,
		RefreshS:     choice.RefreshS,
		CallsPerDay:  provider.CallsPerDay(choice.RefreshS),
		LimitWarning: provider.LimitWarning(choice.Name, choice.RefreshS),
	}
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
	return a.publicSettingsLocked(), nil
}

// UpdateSettings changes radius, units, or refresh interval.
func (a *App) UpdateSettings(radiusNM int, units string, refreshS int) (settings.Settings, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.RadiusNM = radiusNM
	a.cfg.Units = units
	if refreshS != a.cfg.RefreshS {
		a.cfg.RefreshChosen = true
	}
	a.cfg.RefreshS = refreshS
	a.cfg = a.cfg.Normalized()
	if err := settings.Save(a.path, a.cfg); err != nil {
		return settings.Settings{}, err
	}
	a.applyProviderLocked()
	return a.publicSettingsLocked(), nil
}

// SetAPIKey saves an airplanes.live key. An empty key clears it.
func (a *App) SetAPIKey(key string) (State, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.cfg.APIKey = strings.TrimSpace(key)
	a.cfg = a.cfg.Normalized()
	if err := settings.Save(a.path, a.cfg); err != nil {
		return State{}, err
	}
	a.applyProviderLocked()
	choice := provider.Select(a.cfg.APIKey, a.cfg.RefreshS)
	return a.stateLocked(choice), nil
}

// RefreshBoard fetches overhead flights. Errors keep the last good snapshot.
func (a *App) RefreshBoard() board.Snapshot {
	a.mu.Lock()
	cfg := a.cfg
	choice := provider.Select(cfg.APIKey, cfg.RefreshS)
	cfg.RefreshS = choice.RefreshS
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
