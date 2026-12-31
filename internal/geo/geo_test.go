package geo

import (
	"math"
	"testing"
)

func TestHaversineNMMontrealToNearby(t *testing.T) {
	origin := Point{Lat: 45.5017, Lon: -73.5673}
	// About 1.67 nm north of Montréal city centre.
	north := Point{Lat: 45.5295, Lon: -73.5673}
	got := HaversineNM(origin, north)
	if math.Abs(got-1.668) > 0.05 {
		t.Fatalf("distance = %.3f nm, want about 1.67 nm", got)
	}
}

func TestBearingAndCompass(t *testing.T) {
	origin := Point{Lat: 45.5017, Lon: -73.5673}
	east := Point{Lat: 45.5017, Lon: -73.50}
	bearing := BearingDeg(origin, east)
	if bearing < 80 || bearing > 100 {
		t.Fatalf("bearing = %.1f, want near 90", bearing)
	}
	if Compass16(48) != "NE" {
		t.Fatalf("Compass16(48) = %s, want NE", Compass16(48))
	}
}

func TestFormatDistanceDefaultKM(t *testing.T) {
	if got := FormatDistance(1.673, "aviation"); got != "3.1 km" {
		t.Fatalf("FormatDistance = %q, want 3.1 km", got)
	}
}

func TestFormatAltitudeAndSpeed(t *testing.T) {
	if got := FormatAltitude(34000, false, "aviation"); got != "34,000 ft" {
		t.Fatalf("altitude = %q", got)
	}
	if got := FormatSpeed(478, "aviation"); got != "478 kt" {
		t.Fatalf("speed = %q", got)
	}
	if got := FormatAltitude(0, true, "aviation"); got != "GND" {
		t.Fatalf("ground = %q", got)
	}
}
