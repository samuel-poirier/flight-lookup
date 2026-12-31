package provider

import (
	"testing"
)

func TestSelectUsesAirplanesWhenKeyPresent(t *testing.T) {
	t.Setenv("AIRPLANES_LIVE_API_KEY", "")
	got := Select("secret-key", 300)
	if got.Name != SourceAirplanes || !got.Keyed || got.RefreshS != 300 {
		t.Fatalf("choice = %+v", got)
	}
	if got.Client.APIKey != "secret-key" || got.Client.BaseURL != "https://api.airplanes.live" {
		t.Fatalf("client = %+v", got.Client)
	}
	if got.Label != "Data: airplanes.live (key)" {
		t.Fatalf("label = %q", got.Label)
	}
}

func TestSelectFallsBackToADSBLolAndKeepsInterval(t *testing.T) {
	t.Setenv("AIRPLANES_LIVE_API_KEY", "")
	got := Select("", 300)
	if got.Name != SourceADSBLol || got.Keyed {
		t.Fatalf("choice = %+v", got)
	}
	if got.RefreshS != 300 {
		t.Fatalf("refresh = %d, want 300", got.RefreshS)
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
	got := Select("", 300)
	if !got.Keyed || got.Client.APIKey != "env-key" {
		t.Fatalf("choice = %+v", got)
	}
}

func TestCallsPerDay(t *testing.T) {
	if got := CallsPerDay(300); got != 288 {
		t.Fatalf("5 min = %d, want 288", got)
	}
	if got := CallsPerDay(120); got != 720 {
		t.Fatalf("2 min = %d, want 720", got)
	}
	if got := CallsPerDay(30); got != 2880 {
		t.Fatalf("30 s = %d, want 2880", got)
	}
}

func TestOverLimitWarnsForADSBLolOnly(t *testing.T) {
	if !OverDailyLimit(SourceADSBLol, 120) {
		t.Fatal("2 min on adsb.lol should exceed 500/day")
	}
	if OverDailyLimit(SourceADSBLol, 300) {
		t.Fatal("5 min on adsb.lol is 288/day and should not warn")
	}
	if OverDailyLimit(SourceAirplanes, 30) {
		t.Fatal("airplanes.live has no documented daily cap in this app")
	}
}

func TestLimitWarningText(t *testing.T) {
	got := LimitWarning(SourceADSBLol, 120)
	want := "About 720 calls/day exceeds adsb.lol's 500/day limit. Manual REFRESH also counts."
	if got != want {
		t.Fatalf("warning = %q", got)
	}
	if LimitWarning(SourceADSBLol, 300) != "" {
		t.Fatal("5 min should not warn")
	}
	if LimitWarning(SourceAirplanes, 30) != "" {
		t.Fatal("keyed source should not invent a daily warning")
	}
}
