// Package adsbdb looks up airline, IATA flight number, and route by callsign.
package adsbdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.adsbdb.com/v0"
	UserAgent      = "flight-lookup/1.0 (personal overhead display; non-commercial)"
	DefaultTTL     = 24 * time.Hour
	NegativeTTL    = 30 * time.Minute
	minInterval    = 200 * time.Millisecond
)

// ErrNotFound means adsbdb has no route for the callsign.
var ErrNotFound = errors.New("adsbdb: unknown callsign")

// Route is the subset of a callsign lookup the board needs.
type Route struct {
	Callsign     string `json:"callsign"`
	CallsignIATA string `json:"callsign_iata"`
	AirlineName  string `json:"airline_name"`
	AirlineIATA  string `json:"airline_iata"`
	AirlineICAO  string `json:"airline_icao"`
	OriginIATA   string `json:"origin_iata"`
	DestIATA     string `json:"dest_iata"`
	OriginCity   string `json:"origin_city"`
	DestCity     string `json:"dest_city"`
	OriginName   string `json:"origin_name"`
	DestName     string `json:"dest_name"`
}

type cacheEntry struct {
	Route     Route     `json:"route"`
	Missing   bool      `json:"missing"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Client fetches and caches callsign routes.
type Client struct {
	BaseURL     string
	HTTP        *http.Client
	UserAgent   string
	TTL         time.Duration
	MinInterval time.Duration
	CachePath   string

	mu       sync.Mutex
	mem      map[string]cacheEntry
	lastCall time.Time
	loaded   bool
}

// New returns a client with in-memory caching. Set CachePath to persist.
func New() *Client {
	return &Client{
		BaseURL:     DefaultBaseURL,
		HTTP:        &http.Client{Timeout: 10 * time.Second},
		UserAgent:   UserAgent,
		TTL:         DefaultTTL,
		MinInterval: minInterval,
		mem:         map[string]cacheEntry{},
	}
}

type apiResponse struct {
	Response json.RawMessage `json:"response"`
}

type flightEnvelope struct {
	Flightroute struct {
		Callsign     string `json:"callsign"`
		CallsignIATA string `json:"callsign_iata"`
		Airline      *struct {
			Name string `json:"name"`
			ICAO string `json:"icao"`
			IATA string `json:"iata"`
		} `json:"airline"`
		Origin      airport `json:"origin"`
		Destination airport `json:"destination"`
	} `json:"flightroute"`
}

type airport struct {
	IATA         string `json:"iata_code"`
	ICAO         string `json:"icao_code"`
	Municipality string `json:"municipality"`
	Name         string `json:"name"`
}

// Lookup returns a cached or freshly fetched route.
func (c *Client) Lookup(ctx context.Context, callsign string) (Route, error) {
	key := normalize(callsign)
	if key == "" {
		return Route{}, ErrNotFound
	}
	c.mu.Lock()
	c.ensureLoadedLocked()
	if entry, ok := c.mem[key]; ok && time.Now().Before(entry.ExpiresAt) {
		c.mu.Unlock()
		if entry.Missing {
			return Route{}, ErrNotFound
		}
		return entry.Route, nil
	}
	c.mu.Unlock()

	route, err := c.fetch(ctx, key)
	c.mu.Lock()
	defer c.mu.Unlock()
	ttl := c.TTL
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			c.mem[key] = cacheEntry{Missing: true, ExpiresAt: time.Now().Add(NegativeTTL)}
			_ = c.persistLocked()
		}
		return Route{}, err
	}
	c.mem[key] = cacheEntry{Route: route, ExpiresAt: time.Now().Add(ttl)}
	_ = c.persistLocked()
	return route, nil
}

func (c *Client) fetch(ctx context.Context, callsign string) (Route, error) {
	if err := c.waitTurn(ctx); err != nil {
		return Route{}, err
	}
	base := strings.TrimRight(c.BaseURL, "/")
	endpoint := base + "/callsign/" + url.PathEscape(callsign)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Route{}, err
	}
	ua := c.UserAgent
	if ua == "" {
		ua = UserAgent
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return Route{}, fmt.Errorf("adsbdb: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Route{}, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return Route{}, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return Route{}, fmt.Errorf("adsbdb status %d", resp.StatusCode)
	}
	var raw apiResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return Route{}, fmt.Errorf("adsbdb decode: %w", err)
	}
	var asString string
	if err := json.Unmarshal(raw.Response, &asString); err == nil {
		return Route{}, ErrNotFound
	}
	var env flightEnvelope
	if err := json.Unmarshal(raw.Response, &env); err != nil {
		return Route{}, fmt.Errorf("adsbdb decode route: %w", err)
	}
	fr := env.Flightroute
	if fr.Destination.IATA == "" && fr.Destination.ICAO == "" {
		return Route{}, ErrNotFound
	}
	route := Route{
		Callsign:     fr.Callsign,
		CallsignIATA: strings.TrimSpace(fr.CallsignIATA),
		OriginIATA:   firstCode(fr.Origin.IATA, fr.Origin.ICAO),
		DestIATA:     firstCode(fr.Destination.IATA, fr.Destination.ICAO),
		OriginCity:   fr.Origin.Municipality,
		DestCity:     fr.Destination.Municipality,
		OriginName:   fr.Origin.Name,
		DestName:     fr.Destination.Name,
	}
	if fr.Airline != nil {
		route.AirlineName = fr.Airline.Name
		route.AirlineIATA = fr.Airline.IATA
		route.AirlineICAO = fr.Airline.ICAO
	}
	return route, nil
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

func normalize(callsign string) string {
	return strings.ToUpper(strings.TrimSpace(callsign))
}

func firstCode(iata, icao string) string {
	if strings.TrimSpace(iata) != "" {
		return strings.TrimSpace(iata)
	}
	return strings.TrimSpace(icao)
}
