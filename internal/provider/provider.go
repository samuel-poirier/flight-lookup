// Package provider chooses the live aircraft source.
package provider

import (
	"os"
	"strings"

	"github.com/samuel-poirier/flight-lookup/internal/airplanes"
)

const (
	// ADSBLolDailyLimit is the published no-key quota, requests per day per IP.
	ADSBLolDailyLimit = 500
	// FallbackRefreshS keeps auto-refresh inside that quota and leaves room
	// for manual refreshes. 480 automatic calls at 180 s uses 480 of 500.
	FallbackRefreshS = 180
	SourceAirplanes  = "airplanes.live"
	SourceADSBLol    = "adsb.lol"
)

// Choice is the active live source.
type Choice struct {
	Client   *airplanes.Client
	Name     string
	Label    string
	RefreshS int
	Keyed    bool
}

// Key returns the airplanes.live key from settings, then the environment.
func Key(settingsKey string) string {
	if k := strings.TrimSpace(settingsKey); k != "" {
		return k
	}
	return strings.TrimSpace(os.Getenv(airplanes.APIKeyEnv))
}

// Select uses airplanes.live when a key is present, otherwise adsb.lol.
func Select(settingsKey string, requestedRefreshS int) Choice {
	key := Key(settingsKey)
	if key != "" {
		c := airplanes.New()
		c.APIKey = key
		refresh := requestedRefreshS
		if refresh < 15 {
			refresh = 30
		}
		return Choice{
			Client:   c,
			Name:     SourceAirplanes,
			Label:    "Data: airplanes.live (key)",
			RefreshS: refresh,
			Keyed:    true,
		}
	}
	refresh := FallbackRefreshS
	if requestedRefreshS > refresh {
		refresh = requestedRefreshS
	}
	return Choice{
		Client:   airplanes.NewADSBLol(),
		Name:     SourceADSBLol,
		Label:    "Data: adsb.lol (free)",
		RefreshS: refresh,
		Keyed:    false,
	}
}
