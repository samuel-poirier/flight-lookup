// Package provider chooses the live aircraft source.
package provider

import (
	"fmt"
	"os"
	"strings"

	"github.com/samuel-poirier/flight-lookup/internal/airplanes"
	"github.com/samuel-poirier/flight-lookup/internal/settings"
)

const (
	// ADSBLolDailyLimit is the published no-key quota, requests per day per IP.
	ADSBLolDailyLimit = 500
	SourceAirplanes   = "airplanes.live"
	SourceADSBLol     = "adsb.lol"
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
// Both sources use the configured interval. The default is 5 minutes.
func Select(settingsKey string, requestedRefreshS int) Choice {
	refresh := requestedRefreshS
	if refresh < 15 {
		refresh = settings.DefaultRefreshS
	}
	key := Key(settingsKey)
	if key != "" {
		c := airplanes.New()
		c.APIKey = key
		return Choice{
			Client:   c,
			Name:     SourceAirplanes,
			Label:    "Data: airplanes.live (key)",
			RefreshS: refresh,
			Keyed:    true,
		}
	}
	return Choice{
		Client:   airplanes.NewADSBLol(),
		Name:     SourceADSBLol,
		Label:    "Data: adsb.lol (free)",
		RefreshS: refresh,
		Keyed:    false,
	}
}

// CallsPerDay is the approximate automatic request count for one interval.
func CallsPerDay(intervalS int) int {
	if intervalS <= 0 {
		return 0
	}
	return 86400 / intervalS
}

// OverDailyLimit reports whether automatic calls would exceed the active
// source's documented daily quota. airplanes.live has no daily cap recorded
// here, so it never warns.
func OverDailyLimit(source string, intervalS int) bool {
	if source != SourceADSBLol {
		return false
	}
	return CallsPerDay(intervalS) > ADSBLolDailyLimit
}

// LimitWarning is the Settings warning for an over-quota interval.
func LimitWarning(source string, intervalS int) string {
	if !OverDailyLimit(source, intervalS) {
		return ""
	}
	return fmt.Sprintf("About %d calls/day exceeds adsb.lol's %d/day limit. Manual REFRESH also counts.", CallsPerDay(intervalS), ADSBLolDailyLimit)
}
