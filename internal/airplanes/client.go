// Package airplanes is a client for the public airplanes.live v2 point API.
package airplanes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.airplanes.live"
	ADSBLolBaseURL = "https://api.adsb.lol"
	UserAgent      = "flight-lookup/1.0 (personal overhead display; non-commercial)"
	APIKeyEnv      = "AIRPLANES_LIVE_API_KEY"
	minInterval    = time.Second
)

// Aircraft is one overhead target with a usable position.
type Aircraft struct {
	Hex          string
	Callsign     string
	Registration string
	TypeCode     string
	Description  string
	Lat          float64
	Lon          float64
	AltitudeFt   float64
	OnGround     bool
	SpeedKt      float64
	TrackDeg     float64
	HasTrack     bool
}

// Client fetches aircraft around a point. It never exceeds one request per second.
type Client struct {
	Name        string
	BaseURL     string
	HTTP        *http.Client
	UserAgent   string
	APIKey      string
	MinInterval time.Duration

	mu       sync.Mutex
	lastCall time.Time
}

// New returns a client aimed at the public API.
func New() *Client {
	return &Client{
		Name:        "airplanes.live",
		BaseURL:     DefaultBaseURL,
		HTTP:        &http.Client{Timeout: 12 * time.Second},
		UserAgent:   UserAgent,
		APIKey:      os.Getenv(APIKeyEnv),
		MinInterval: minInterval,
	}
}

// NewADSBLol returns a client for the adsb.lol v2 point API.
func NewADSBLol() *Client {
	return &Client{
		Name:        "adsb.lol",
		BaseURL:     ADSBLolBaseURL,
		HTTP:        &http.Client{Timeout: 12 * time.Second},
		UserAgent:   UserAgent,
		MinInterval: minInterval,
	}
}

type pointResponse struct {
	AC    []rawAircraft `json:"ac"`
	Msg   string        `json:"msg"`
	Total int           `json:"total"`
}

type rawAircraft struct {
	Hex     string          `json:"hex"`
	Flight  string          `json:"flight"`
	R       string          `json:"r"`
	T       string          `json:"t"`
	Desc    string          `json:"desc"`
	Lat     *float64        `json:"lat"`
	Lon     *float64        `json:"lon"`
	AltBaro json.RawMessage `json:"alt_baro"`
	AltGeom *float64        `json:"alt_geom"`
	GS      *float64        `json:"gs"`
	Track   *float64        `json:"track"`
}

// Nearby returns aircraft within radiusNM of lat/lon.
func (c *Client) Nearby(ctx context.Context, lat, lon float64, radiusNM int) ([]Aircraft, error) {
	if err := c.waitTurn(ctx); err != nil {
		return nil, err
	}
	base := strings.TrimRight(c.BaseURL, "/")
	url := fmt.Sprintf("%s/v2/point/%s/%s/%d", base, formatCoord(lat), formatCoord(lon), radiusNM)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	ua := c.UserAgent
	if ua == "" {
		ua = UserAgent
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	if c.APIKey != "" {
		req.Header.Set("X-API-Key", c.APIKey)
	}

	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.name(), err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("%s read: %w", c.name(), err)
	}
	if resp.StatusCode != http.StatusOK {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 180 {
			msg = msg[:180]
		}
		if msg == "" {
			return nil, fmt.Errorf("%s status %d", c.name(), resp.StatusCode)
		}
		return nil, fmt.Errorf("%s status %d: %s", c.name(), resp.StatusCode, msg)
	}
	var parsed pointResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("%s decode: %w", c.name(), err)
	}
	out := make([]Aircraft, 0, len(parsed.AC))
	for _, raw := range parsed.AC {
		ac, ok := convert(raw)
		if ok {
			out = append(out, ac)
		}
	}
	return out, nil
}

func (c *Client) waitTurn(ctx context.Context) error {
	interval := c.MinInterval
	if interval <= 0 {
		interval = minInterval
	}
	c.mu.Lock()
	wait := interval - time.Since(c.lastCall)
	if c.lastCall.IsZero() || wait <= 0 {
		c.lastCall = time.Now()
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		c.mu.Lock()
		c.lastCall = time.Now()
		c.mu.Unlock()
		return nil
	}
}

func convert(raw rawAircraft) (Aircraft, bool) {
	if raw.Lat == nil || raw.Lon == nil {
		return Aircraft{}, false
	}
	ac := Aircraft{
		Hex:          strings.TrimSpace(raw.Hex),
		Callsign:     strings.TrimSpace(raw.Flight),
		Registration: strings.TrimSpace(raw.R),
		TypeCode:     strings.TrimSpace(raw.T),
		Description:  strings.TrimSpace(raw.Desc),
		Lat:          *raw.Lat,
		Lon:          *raw.Lon,
	}
	if raw.GS != nil {
		ac.SpeedKt = *raw.GS
	}
	if raw.Track != nil {
		ac.TrackDeg = *raw.Track
		ac.HasTrack = true
	}
	if alt, ground, ok := parseAltitude(raw.AltBaro); ok {
		ac.AltitudeFt = alt
		ac.OnGround = ground
	} else if raw.AltGeom != nil {
		ac.AltitudeFt = *raw.AltGeom
	}
	return ac, true
}

func parseAltitude(raw json.RawMessage) (float64, bool, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false, false
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, false, true
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		if strings.EqualFold(strings.TrimSpace(s), "ground") {
			return 0, true, true
		}
	}
	return 0, false, false
}

func (c *Client) name() string {
	if c.Name != "" {
		return c.Name
	}
	return "airplanes.live"
}

func formatCoord(v float64) string {
	return strconv.FormatFloat(v, 'f', 4, 64)
}
