package geo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// IPWhoIS is the no-key IP geolocation service used by Detect automatically.
	IPWhoISURL = "https://ipwho.is/"
	// OpenMeteoGeocode is the no-key city geocoder used by Enter manually.
	OpenMeteoGeocode = "https://geocoding-api.open-meteo.com/v1/search"
	locateUserAgent  = "flight-lookup/1.0 (personal overhead display; non-commercial)"
)

// Place is a resolved location.
type Place struct {
	Lat   float64 `json:"lat"`
	Lon   float64 `json:"lon"`
	Label string  `json:"label"`
}

// Locator talks to IP geolocation and city search endpoints.
type Locator struct {
	HTTP       *http.Client
	IPURL      string
	GeocodeURL string
	UserAgent  string
}

// NewLocator returns a locator aimed at the public services.
func NewLocator() *Locator {
	return &Locator{
		HTTP:       &http.Client{Timeout: 10 * time.Second},
		IPURL:      IPWhoISURL,
		GeocodeURL: OpenMeteoGeocode,
		UserAgent:  locateUserAgent,
	}
}

type ipWhoResponse struct {
	Success    bool    `json:"success"`
	Message    string  `json:"message"`
	City       string  `json:"city"`
	Region     string  `json:"region"`
	RegionCode string  `json:"region_code"`
	Country    string  `json:"country"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
}

// Detect asks ipwho.is for the public IP location of this device.
func (l *Locator) Detect(ctx context.Context) (Place, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.ipURL(), nil)
	if err != nil {
		return Place{}, err
	}
	req.Header.Set("User-Agent", l.ua())
	req.Header.Set("Accept", "application/json")
	resp, err := l.http().Do(req)
	if err != nil {
		return Place{}, fmt.Errorf("location detect: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Place{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Place{}, fmt.Errorf("location detect status %d", resp.StatusCode)
	}
	var parsed ipWhoResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Place{}, fmt.Errorf("location detect decode: %w", err)
	}
	if !parsed.Success {
		msg := parsed.Message
		if msg == "" {
			msg = "lookup failed"
		}
		return Place{}, fmt.Errorf("location detect: %s", msg)
	}
	label := parsed.City
	if parsed.RegionCode != "" {
		label = strings.TrimSpace(parsed.City + ", " + parsed.RegionCode)
	} else if parsed.Region != "" {
		label = strings.TrimSpace(parsed.City + ", " + parsed.Region)
	}
	if label == "" {
		label = parsed.Country
	}
	return Place{Lat: parsed.Latitude, Lon: parsed.Longitude, Label: label}, nil
}

type geocodeResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
	} `json:"results"`
}

// GeocodeCity resolves a city name with Open-Meteo.
func (l *Locator) GeocodeCity(ctx context.Context, city string) (Place, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return Place{}, fmt.Errorf("city is empty")
	}
	u, err := url.Parse(l.geocodeURL())
	if err != nil {
		return Place{}, err
	}
	q := u.Query()
	q.Set("name", city)
	q.Set("count", "1")
	q.Set("language", "en")
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Place{}, err
	}
	req.Header.Set("User-Agent", l.ua())
	req.Header.Set("Accept", "application/json")
	resp, err := l.http().Do(req)
	if err != nil {
		return Place{}, fmt.Errorf("geocode: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Place{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Place{}, fmt.Errorf("geocode status %d", resp.StatusCode)
	}
	var parsed geocodeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Place{}, fmt.Errorf("geocode decode: %w", err)
	}
	if len(parsed.Results) == 0 {
		return Place{}, fmt.Errorf("no city matched %q", city)
	}
	hit := parsed.Results[0]
	label := hit.Name
	if hit.Admin1 != "" {
		label = hit.Name + ", " + hit.Admin1
	} else if hit.Country != "" {
		label = hit.Name + ", " + hit.Country
	}
	return Place{Lat: hit.Latitude, Lon: hit.Longitude, Label: label}, nil
}

func (l *Locator) http() *http.Client {
	if l.HTTP != nil {
		return l.HTTP
	}
	return http.DefaultClient
}

func (l *Locator) ua() string {
	if l.UserAgent != "" {
		return l.UserAgent
	}
	return locateUserAgent
}

func (l *Locator) ipURL() string {
	if l.IPURL != "" {
		return l.IPURL
	}
	return IPWhoISURL
}

func (l *Locator) geocodeURL() string {
	if l.GeocodeURL != "" {
		return l.GeocodeURL
	}
	return OpenMeteoGeocode
}
