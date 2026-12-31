// Package geo holds distance, bearing, and display helpers for overhead flights.
package geo

import (
	"fmt"
	"math"
)

const earthRadiusNM = 3440.065

// Point is a WGS84 coordinate in decimal degrees.
type Point struct {
	Lat float64
	Lon float64
}

// HaversineNM returns the great-circle distance in nautical miles.
func HaversineNM(a, b Point) float64 {
	lat1 := rad(a.Lat)
	lat2 := rad(b.Lat)
	dLat := rad(b.Lat - a.Lat)
	dLon := rad(b.Lon - a.Lon)
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * earthRadiusNM * math.Asin(math.Min(1, math.Sqrt(h)))
}

// BearingDeg returns the initial bearing from a to b, degrees clockwise from north.
func BearingDeg(a, b Point) float64 {
	lat1 := rad(a.Lat)
	lat2 := rad(b.Lat)
	dLon := rad(b.Lon - a.Lon)
	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	deg := math.Atan2(y, x) * 180 / math.Pi
	if deg < 0 {
		deg += 360
	}
	return deg
}

// Compass16 returns a 16-point compass label for a bearing in degrees.
func Compass16(bearing float64) string {
	dirs := []string{"N", "NNE", "NE", "ENE", "E", "ESE", "SE", "SSE", "S", "SSW", "SW", "WSW", "W", "WNW", "NW", "NNW"}
	idx := int(math.Mod(bearing+11.25, 360) / 22.5)
	if idx < 0 {
		idx = 0
	}
	if idx > 15 {
		idx = 15
	}
	return dirs[idx]
}

// NMToKM converts nautical miles to kilometres.
func NMToKM(nm float64) float64 {
	return nm * 1.852
}

// FormatDistance formats a distance given in nautical miles.
func FormatDistance(nm float64, units string) string {
	switch units {
	case "imperial":
		return fmt.Sprintf("%.1f mi", nm*1.15078)
	case "nautical":
		return fmt.Sprintf("%.1f nm", nm)
	default:
		return fmt.Sprintf("%.1f km", NMToKM(nm))
	}
}

// FormatAltitude formats feet according to the units setting.
func FormatAltitude(feet float64, onGround bool, units string) string {
	if onGround {
		return "GND"
	}
	if units == "metric" {
		return fmt.Sprintf("%.0f m", feet*0.3048)
	}
	return fmt.Sprintf("%s ft", commaInt(int(math.Round(feet))))
}

// FormatSpeed formats knots according to the units setting.
func FormatSpeed(knots float64, units string) string {
	switch units {
	case "metric":
		return fmt.Sprintf("%.0f km/h", knots*1.852)
	case "imperial":
		return fmt.Sprintf("%.0f mph", knots*1.15078)
	default:
		return fmt.Sprintf("%.0f kt", knots)
	}
}

func commaInt(n int) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return sign + s
	}
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, byte(c))
	}
	return sign + string(out)
}

func rad(deg float64) float64 {
	return deg * math.Pi / 180
}
