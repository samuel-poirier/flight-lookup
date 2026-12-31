// Package settings persists the dashboard location, radius, and units.
package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	DefaultRadiusNM  = 25
	DefaultRefreshS  = 300
	DefaultUnits     = "aviation"
	ExampleLat       = 45.5017
	ExampleLon       = -73.5673
	ExampleCityLabel = "Montréal, QC"
	oldKeyedRefreshS = 30
	oldFreeRefreshS  = 180
)

// Settings is the on-disk configuration.
type Settings struct {
	LocationSet   bool    `json:"location_set"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	Label         string  `json:"label"`
	RadiusNM      int     `json:"radius_nm"`
	Units         string  `json:"units"`
	RefreshS      int     `json:"refresh_s"`
	RefreshChosen bool    `json:"refresh_chosen,omitempty"`
	APIKey        string  `json:"api_key,omitempty"`
}

// Default returns unset location with board defaults.
func Default() Settings {
	return Settings{
		RadiusNM: DefaultRadiusNM,
		Units:    DefaultUnits,
		RefreshS: DefaultRefreshS,
	}
}

// Path returns the JSON file under the user config directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "flight-lookup", "settings.json"), nil
}

// Load reads settings from path. A missing file yields defaults.
// Old default intervals of 30 s and 180 s migrate to 5 minutes unless the
// file marks the interval as an explicit choice. A migrated file is rewritten.
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Settings{}, err
	}
	s := Default()
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, err
	}
	before := s.RefreshS
	s = s.Normalized()
	if s.RefreshS != before {
		if err := Save(path, s); err != nil {
			return Settings{}, err
		}
	}
	return s, nil
}

// Save writes settings to path, creating parent directories.
func Save(path string, s Settings) error {
	s = s.Normalized()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Normalized clamps radius, units, and refresh interval.
func (s Settings) Normalized() Settings {
	switch s.RadiusNM {
	case 10, 25, 50, 100:
	default:
		s.RadiusNM = DefaultRadiusNM
	}
	switch s.Units {
	case "aviation", "metric", "imperial", "nautical":
	default:
		s.Units = DefaultUnits
	}
	if !s.RefreshChosen && (s.RefreshS == oldKeyedRefreshS || s.RefreshS == oldFreeRefreshS) {
		s.RefreshS = DefaultRefreshS
	}
	if s.RefreshS < 15 {
		s.RefreshS = DefaultRefreshS
	}
	if s.Label == "" && s.LocationSet {
		s.Label = ExampleCityLabel
	}
	return s
}

// ValidRadii are the startup and settings choices.
func ValidRadii() []int {
	return []int{10, 25, 50, 100}
}

// RefreshPresets are the Settings interval choices, in seconds.
// 30 s is offered only when an airplanes.live key is active.
func RefreshPresets(keyed bool) []int {
	presets := []int{60, 120, 180, 300, 600, 900}
	if keyed {
		return append([]int{30}, presets...)
	}
	return presets
}
