package board

import (
	"context"
	"errors"
	"testing"

	"github.com/samuel-poirier/flight-lookup/internal/adsbdb"
	"github.com/samuel-poirier/flight-lookup/internal/airplanes"
	"github.com/samuel-poirier/flight-lookup/internal/settings"
)

type fakeNearby struct {
	aircraft []airplanes.Aircraft
	err      error
}

func (f fakeNearby) Nearby(ctx context.Context, lat, lon float64, radiusNM int) ([]airplanes.Aircraft, error) {
	return f.aircraft, f.err
}

type fakeRoutes struct {
	routes map[string]adsbdb.Route
}

func (f fakeRoutes) Lookup(ctx context.Context, callsign string) (adsbdb.Route, error) {
	if r, ok := f.routes[callsign]; ok {
		return r, nil
	}
	return adsbdb.Route{}, adsbdb.ErrNotFound
}

func TestRefreshSortsByDistanceAndEnrichesClosest(t *testing.T) {
	lat, lon := 45.52, -73.55
	farLat, farLon := 45.60, -73.40
	b := &Builder{
		Nearby: fakeNearby{aircraft: []airplanes.Aircraft{
			{Hex: "bbb", Callsign: "WJA571", Lat: farLat, Lon: farLon, AltitudeFt: 12300, SpeedKt: 300, TrackDeg: 90, HasTrack: true, Registration: "C-GWJT", Description: "Boeing 737"},
			{Hex: "aaa", Callsign: "ACA871", Lat: lat, Lon: lon, AltitudeFt: 34000, SpeedKt: 478, TrackDeg: 48, HasTrack: true, Registration: "C-FNOE", Description: "Boeing 787-9"},
		}},
		Routes: fakeRoutes{routes: map[string]adsbdb.Route{
			"ACA871": {CallsignIATA: "AC871", AirlineIATA: "AC", AirlineName: "Air Canada", OriginIATA: "YUL", DestIATA: "CDG", OriginCity: "Montréal", DestCity: "Paris"},
		}},
	}
	cfg := settings.Settings{LocationSet: true, Lat: settings.ExampleLat, Lon: settings.ExampleLon, Label: settings.ExampleCityLabel, RadiusNM: 25, Units: "aviation", RefreshS: 30}
	snap := b.Refresh(context.Background(), cfg)
	if snap.Error != "" {
		t.Fatal(snap.Error)
	}
	if len(snap.Flights) != 2 {
		t.Fatalf("flights = %d", len(snap.Flights))
	}
	if snap.Flights[0].FlightNumber != "AC871" {
		t.Fatalf("closest = %+v", snap.Flights[0])
	}
	if snap.Flights[0].DistanceNM >= snap.Flights[1].DistanceNM {
		t.Fatal("expected closest flight first")
	}
	if snap.Flights[1].FlightNumber != "WJA571" {
		t.Fatalf("unknown callsign should stay raw, got %s", snap.Flights[1].FlightNumber)
	}
}

func TestRefreshKeepsLastDataOnError(t *testing.T) {
	b := &Builder{
		Nearby: fakeNearby{aircraft: []airplanes.Aircraft{
			{Hex: "aaa", Callsign: "ACA871", Lat: 45.52, Lon: -73.55, AltitudeFt: 34000},
		}},
	}
	cfg := settings.Default()
	cfg.LocationSet = true
	cfg.Lat = settings.ExampleLat
	cfg.Lon = settings.ExampleLon
	cfg.Label = settings.ExampleCityLabel
	first := b.Refresh(context.Background(), cfg)
	if len(first.Flights) != 1 {
		t.Fatalf("first = %+v", first)
	}
	b.Nearby = fakeNearby{err: errors.New("network down")}
	second := b.Refresh(context.Background(), cfg)
	if !second.Stale || second.Error == "" {
		t.Fatalf("expected stale error, got %+v", second)
	}
	if len(second.Flights) != 1 {
		t.Fatal("expected last flights to remain")
	}
}

func TestRefreshMapsAirplanesAuthError(t *testing.T) {
	b := &Builder{
		Nearby: fakeNearby{err: errors.New(`airplanes.live status 403: {"message":"Missing or invalid API key. To get an API key, contact us at contact@airplanes.live or visit https://airplanes.live/api-plans/"}`)},
	}
	cfg := settings.Default()
	cfg.LocationSet = true
	cfg.Lat = settings.ExampleLat
	cfg.Lon = settings.ExampleLon
	cfg.Label = settings.ExampleCityLabel
	snap := b.Refresh(context.Background(), cfg)
	want := "airplanes.live key rejected"
	if snap.Error != want {
		t.Fatalf("error = %q, want %q", snap.Error, want)
	}
}

func TestRefreshMapsUnavailableSource(t *testing.T) {
	b := &Builder{
		Nearby: fakeNearby{err: errors.New("adsb.lol status 429")},
	}
	cfg := settings.Default()
	cfg.LocationSet = true
	cfg.Lat = settings.ExampleLat
	cfg.Lon = settings.ExampleLon
	snap := b.Refresh(context.Background(), cfg)
	if snap.Error != "source unavailable" {
		t.Fatalf("error = %q", snap.Error)
	}
}

func TestRefreshSkipsGroundAircraft(t *testing.T) {
	b := &Builder{
		Nearby: fakeNearby{aircraft: []airplanes.Aircraft{
			{Hex: "gnd", Callsign: "ACA1", Lat: 45.47, Lon: -73.74, OnGround: true},
		}},
	}
	cfg := settings.Default()
	cfg.Lat = settings.ExampleLat
	cfg.Lon = settings.ExampleLon
	snap := b.Refresh(context.Background(), cfg)
	if len(snap.Flights) != 0 {
		t.Fatalf("ground aircraft should be omitted, got %+v", snap.Flights)
	}
}
