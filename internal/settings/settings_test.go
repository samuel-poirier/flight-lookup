package settings

import (
	"os"
	"path/filepath"
	"strconv"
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
	if got.RadiusNM != 25 || got.RefreshS != 300 || got.Units != "aviation" {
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
		RefreshS:    300,
		APIKey:      "test-key",
	}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !got.LocationSet || got.Lat != ExampleLat || got.RadiusNM != 50 || got.Units != "metric" || got.APIKey != "test-key" || got.RefreshS != 300 {
		t.Fatalf("loaded = %+v", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestRefreshPresetsHideThirtySecondsWithoutKey(t *testing.T) {
	free := RefreshPresets(false)
	if len(free) != 6 || free[0] != 60 || free[3] != 300 {
		t.Fatalf("free presets = %v", free)
	}
	keyed := RefreshPresets(true)
	if len(keyed) != 7 || keyed[0] != 30 {
		t.Fatalf("keyed presets = %v", keyed)
	}
}

func TestNormalizedRejectsUnknownRadius(t *testing.T) {
	got := Settings{RadiusNM: 7, Units: "nope"}.Normalized()
	if got.RadiusNM != 25 || got.Units != "aviation" {
		t.Fatalf("normalized = %+v", got)
	}
}

func TestLoadMigratesOldDefaultRefresh(t *testing.T) {
	for _, old := range []int{30, 180} {
		path := filepath.Join(t.TempDir(), "settings.json")
		raw := []byte(`{"location_set":true,"lat":45.5017,"lon":-73.5673,"label":"Montréal, QC","radius_nm":25,"units":"aviation","refresh_s":` + strconv.Itoa(old) + `}`)
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if got.RefreshS != 300 {
			t.Fatalf("old default %d migrated to %d, want 300", old, got.RefreshS)
		}
		if got.RefreshChosen {
			t.Fatal("migrated default should not be marked chosen")
		}
	}
}

func TestLoadKeepsExplicitRefreshChoice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	raw := []byte(`{"location_set":true,"lat":45.5017,"lon":-73.5673,"label":"Montréal, QC","radius_nm":25,"units":"aviation","refresh_s":120,"refresh_chosen":true}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.RefreshS != 120 || !got.RefreshChosen {
		t.Fatalf("explicit choice = %+v", got)
	}
}

func TestLoadKeepsOldExplicitNonDefaultRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	raw := []byte(`{"location_set":true,"lat":45.5017,"lon":-73.5673,"label":"Montréal, QC","radius_nm":25,"units":"aviation","refresh_s":60}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.RefreshS != 60 {
		t.Fatalf("explicit 60 s became %d", got.RefreshS)
	}
}

func TestLoadKeepsChosenThirtySeconds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	raw := []byte(`{"location_set":true,"lat":45.5017,"lon":-73.5673,"label":"Montréal, QC","radius_nm":25,"units":"aviation","refresh_s":30,"refresh_chosen":true}`)
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.RefreshS != 30 || !got.RefreshChosen {
		t.Fatalf("chosen 30 s = %+v", got)
	}
}

func TestSavePersistsChosenRefresh(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	in := Default()
	in.LocationSet = true
	in.Lat = ExampleLat
	in.Lon = ExampleLon
	in.Label = ExampleCityLabel
	in.RefreshS = 120
	in.RefreshChosen = true
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.RefreshS != 120 || !got.RefreshChosen {
		t.Fatalf("persisted = %+v", got)
	}
}
