package provider

import (
	"testing"
)

func TestSelectUsesAirplanesWhenKeyPresent(t *testing.T) {
	t.Setenv("AIRPLANES_LIVE_API_KEY", "")
	got := Select("secret-key", 30)
	if got.Name != SourceAirplanes || !got.Keyed || got.RefreshS != 30 {
		t.Fatalf("choice = %+v", got)
	}
	if got.Client.APIKey != "secret-key" || got.Client.BaseURL != "https://api.airplanes.live" {
		t.Fatalf("client = %+v", got.Client)
	}
	if got.Label != "Data: airplanes.live (key)" {
		t.Fatalf("label = %q", got.Label)
	}
}

func TestSelectFallsBackToADSBLolAndBacksOff(t *testing.T) {
	t.Setenv("AIRPLANES_LIVE_API_KEY", "")
	got := Select("", 30)
	if got.Name != SourceADSBLol || got.Keyed {
		t.Fatalf("choice = %+v", got)
	}
	if got.RefreshS != FallbackRefreshS {
		t.Fatalf("refresh = %d, want %d", got.RefreshS, FallbackRefreshS)
	}
	if got.Label != "Data: adsb.lol (free)" {
		t.Fatalf("label = %q", got.Label)
	}
	if got.Client.BaseURL != "https://api.adsb.lol" {
		t.Fatalf("base = %s", got.Client.BaseURL)
	}
}

func TestSelectUsesEnvKey(t *testing.T) {
	t.Setenv("AIRPLANES_LIVE_API_KEY", "env-key")
	got := Select("", 30)
	if !got.Keyed || got.Client.APIKey != "env-key" {
		t.Fatalf("choice = %+v", got)
	}
}
