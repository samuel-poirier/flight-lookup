package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	got, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatal(err)
	}
	if got.LocationSet {
		t.Fatal("expected location unset")
	}
	if got.RadiusNM != 25 || got.RefreshS != 30 || got.Units != "aviation" {
		t.Fatalf("defaults = %+v", got)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "flight-lookup", "settings.json")
	in := Settings{
		LocationSet: true,
		Lat:         ExampleLat,
		Lon:         ExampleLon,
		Label:       ExampleCityLabel,
		RadiusNM:    50,
		Units:       "metric",
		RefreshS:    30,
		APIKey:      "test-key",
	}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.LocationSet || got.Lat != ExampleLat || got.RadiusNM != 50 || got.Units != "metric" || got.APIKey != "test-key" {
		t.Fatalf("loaded = %+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizedRejectsUnknownRadius(t *testing.T) {
	got := Settings{RadiusNM: 7, Units: "nope"}.Normalized()
	if got.RadiusNM != 25 || got.Units != "aviation" {
		t.Fatalf("normalized = %+v", got)
	}
}
