// Package board turns live aircraft plus cached routes into a dashboard snapshot.
package board

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/samuel-poirier/flight-lookup/internal/adsbdb"
	"github.com/samuel-poirier/flight-lookup/internal/airplanes"
	"github.com/samuel-poirier/flight-lookup/internal/geo"
	"github.com/samuel-poirier/flight-lookup/internal/settings"
)

// Flight is one row on the departure board.
type Flight struct {
	Hex          string  `json:"hex"`
	Callsign     string  `json:"callsign"`
	FlightNumber string  `json:"flight_number"`
	AirlineCode  string  `json:"airline_code"`
	AirlineName  string  `json:"airline_name"`
	Origin       string  `json:"origin"`
	Destination  string  `json:"destination"`
	OriginCity   string  `json:"origin_city"`
	DestCity     string  `json:"dest_city"`
	Aircraft     string  `json:"aircraft"`
	Registration string  `json:"registration"`
	AltitudeFt   float64 `json:"altitude_ft"`
	OnGround     bool    `json:"on_ground"`
	SpeedKt      float64 `json:"speed_kt"`
	TrackDeg     float64 `json:"track_deg"`
	HasTrack     bool    `json:"has_track"`
	DistanceNM   float64 `json:"distance_nm"`
	BearingDeg   float64 `json:"bearing_deg"`
	Compass      string  `json:"compass"`
	AltitudeText string  `json:"altitude_text"`
	SpeedText    string  `json:"speed_text"`
	DistanceText string  `json:"distance_text"`
}

// Snapshot is the full board state sent to the UI.
type Snapshot struct {
	LocationLabel string    `json:"location_label"`
	Lat           float64   `json:"lat"`
	Lon           float64   `json:"lon"`
	RadiusNM      int       `json:"radius_nm"`
	Units         string    `json:"units"`
	RefreshS      int       `json:"refresh_s"`
	Flights       []Flight  `json:"flights"`
	UpdatedAt     time.Time `json:"updated_at"`
	Error         string    `json:"error"`
	Stale         bool      `json:"stale"`
}

// NearbyClient fetches aircraft around a point.
type NearbyClient interface {
	Nearby(ctx context.Context, lat, lon float64, radiusNM int) ([]airplanes.Aircraft, error)
}

// RouteClient looks up a callsign.
type RouteClient interface {
	Lookup(ctx context.Context, callsign string) (adsbdb.Route, error)
}

// Builder assembles snapshots and keeps the last good one.
type Builder struct {
	Nearby NearbyClient
	Routes RouteClient
	last   Snapshot
}

// Refresh fetches aircraft, enriches the closest flights, and sorts by distance.
func (b *Builder) Refresh(ctx context.Context, cfg settings.Settings) Snapshot {
	cfg = cfg.Normalized()
	snap := Snapshot{
		LocationLabel: cfg.Label,
		Lat:           cfg.Lat,
		Lon:           cfg.Lon,
		RadiusNM:      cfg.RadiusNM,
		Units:         cfg.Units,
		RefreshS:      cfg.RefreshS,
		UpdatedAt:     time.Now(),
	}
	aircraft, err := b.Nearby.Nearby(ctx, cfg.Lat, cfg.Lon, cfg.RadiusNM)
	if err != nil {
		msg := UserError(err)
		if len(b.last.Flights) > 0 || !b.last.UpdatedAt.IsZero() {
			stale := b.last
			stale.Error = msg
			stale.Stale = true
			stale.LocationLabel = cfg.Label
			stale.RadiusNM = cfg.RadiusNM
			stale.Units = cfg.Units
			stale.RefreshS = cfg.RefreshS
			return stale
		}
		snap.Error = msg
		return snap
	}

	origin := geo.Point{Lat: cfg.Lat, Lon: cfg.Lon}
	flights := make([]Flight, 0, len(aircraft))
	for _, ac := range aircraft {
		if ac.OnGround {
			continue
		}
		flights = append(flights, b.enrich(ctx, origin, ac, cfg.Units))
	}
	sort.Slice(flights, func(i, j int) bool {
		if flights[i].DistanceNM == flights[j].DistanceNM {
			return flights[i].FlightNumber < flights[j].FlightNumber
		}
		return flights[i].DistanceNM < flights[j].DistanceNM
	})
	snap.Flights = flights
	b.last = snap
	return snap
}

func (b *Builder) enrich(ctx context.Context, origin geo.Point, ac airplanes.Aircraft, units string) Flight {
	pos := geo.Point{Lat: ac.Lat, Lon: ac.Lon}
	dist := geo.HaversineNM(origin, pos)
	bearing := geo.BearingDeg(origin, pos)
	f := Flight{
		Hex:          ac.Hex,
		Callsign:     ac.Callsign,
		FlightNumber: fallbackNumber(ac),
		AirlineCode:  fallbackCode(ac.Callsign),
		AirlineName:  "",
		Aircraft:     aircraftLabel(ac),
		Registration: ac.Registration,
		AltitudeFt:   ac.AltitudeFt,
		OnGround:     ac.OnGround,
		SpeedKt:      ac.SpeedKt,
		TrackDeg:     ac.TrackDeg,
		HasTrack:     ac.HasTrack,
		DistanceNM:   dist,
		BearingDeg:   bearing,
		Compass:      geo.Compass16(bearing),
		AltitudeText: geo.FormatAltitude(ac.AltitudeFt, ac.OnGround, units),
		SpeedText:    geo.FormatSpeed(ac.SpeedKt, units),
		DistanceText: geo.FormatDistance(dist, units),
	}
	if b.Routes == nil || ac.Callsign == "" {
		return f
	}
	route, err := b.Routes.Lookup(ctx, ac.Callsign)
	if err != nil {
		if !errors.Is(err, adsbdb.ErrNotFound) {
			// Keep the raw callsign when the lookup itself fails.
		}
		return f
	}
	if iata := usableIATA(route.CallsignIATA, route.AirlineIATA); iata != "" {
		f.FlightNumber = iata
	}
	if route.AirlineIATA != "" {
		f.AirlineCode = route.AirlineIATA
	} else if route.AirlineICAO != "" {
		f.AirlineCode = route.AirlineICAO
	}
	f.AirlineName = route.AirlineName
	f.Origin = route.OriginIATA
	f.Destination = route.DestIATA
	f.OriginCity = route.OriginCity
	f.DestCity = route.DestCity
	return f
}

func usableIATA(callsignIATA, airlineIATA string) string {
	cs := strings.ToUpper(strings.TrimSpace(callsignIATA))
	if cs == "" {
		return ""
	}
	for _, r := range cs {
		if r >= 'A' && r <= 'Z' {
			return cs
		}
	}
	if airlineIATA != "" {
		return strings.ToUpper(airlineIATA) + cs
	}
	return ""
}

func fallbackNumber(ac airplanes.Aircraft) string {
	if ac.Callsign != "" {
		return ac.Callsign
	}
	if ac.Registration != "" {
		return ac.Registration
	}
	return strings.ToUpper(ac.Hex)
}

func fallbackCode(callsign string) string {
	cs := strings.ToUpper(strings.TrimSpace(callsign))
	if len(cs) >= 2 {
		return cs[:2]
	}
	if cs != "" {
		return cs
	}
	return "--"
}

func aircraftLabel(ac airplanes.Aircraft) string {
	if ac.Description != "" {
		return ac.Description
	}
	if ac.TypeCode != "" {
		return ac.TypeCode
	}
	return "Aircraft"
}

const (
	keyRejectedMessage = "airplanes.live key rejected"
	unavailableMessage = "source unavailable"
)

// UserError turns a fetch failure into the board message.
func UserError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "airplanes.live") && (strings.Contains(lower, "status 403") || strings.Contains(lower, "api key")) {
		return keyRejectedMessage
	}
	if strings.Contains(lower, "status 429") || strings.Contains(lower, "status 5") || strings.Contains(lower, "timeout") || strings.Contains(lower, "connection") {
		return unavailableMessage
	}
	return msg
}

// FormatMeta is the closest-flight subtitle used by tests.
func FormatMeta(f Flight) string {
	track := ""
	if f.HasTrack {
		track = fmt.Sprintf(" · track %03.0f°", f.TrackDeg)
	}
	return fmt.Sprintf("%s · %s · %s · %s %s%s", f.AltitudeText, f.SpeedText, f.DistanceText, f.Compass, "", track)
}
