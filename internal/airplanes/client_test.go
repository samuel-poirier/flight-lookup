package airplanes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNearbyParsesAircraftAndSkipsMissingPosition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/point/45.5017/-73.5673/25" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("missing User-Agent")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ac": []map[string]any{
				{
					"hex": "c01234", "flight": "ACA871  ", "r": "C-FNOE", "t": "B789",
					"desc": "Boeing 787-9", "lat": 45.52, "lon": -73.55,
					"alt_baro": 34000, "gs": 478.2, "track": 48.0,
				},
				{"hex": "abc", "flight": "NOPOS"},
				{"hex": "ddd", "lat": 45.5, "lon": -73.5, "alt_baro": "ground"},
			},
			"msg":   "No error",
			"total": 3,
		})
	}))
	defer srv.Close()

	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	got, err := c.Nearby(context.Background(), 45.5017, -73.5673, 25)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2 aircraft with positions", len(got))
	}
	if got[0].Callsign != "ACA871" {
		t.Fatalf("callsign = %q", got[0].Callsign)
	}
	if got[0].AltitudeFt != 34000 || got[0].SpeedKt != 478.2 {
		t.Fatalf("alt/speed = %v %v", got[0].AltitudeFt, got[0].SpeedKt)
	}
	if !got[1].OnGround {
		t.Fatal("expected ground aircraft to be marked on ground")
	}
}

func TestNearbyRateLimitWaits(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"ac": []any{}, "total": 0})
	}))
	defer srv.Close()

	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = 80 * time.Millisecond
	start := time.Now()
	if _, err := c.Nearby(context.Background(), 45.5017, -73.5673, 25); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Nearby(context.Background(), 45.5017, -73.5673, 25); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits = %d", hits.Load())
	}
	if time.Since(start) < 80*time.Millisecond {
		t.Fatal("second request was not delayed")
	}
}

func TestNearbyHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer srv.Close()
	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	if _, err := c.Nearby(context.Background(), 45.5017, -73.5673, 25); err == nil {
		t.Fatal("expected error")
	}
}

func TestADSBLolNearbyUsesPointPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/point/45.5017/-73.5673/50" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("X-API-Key") != "" {
			t.Errorf("adsb.lol fallback should not send a key")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ac": []map[string]any{
				{"hex": "c006fe", "flight": "CRQ1134", "lat": 45.63, "lon": -73.46, "alt_baro": 4150, "gs": 211.1, "track": 254.0},
			},
			"total": 1,
		})
	}))
	defer srv.Close()
	c := NewADSBLol()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	got, err := c.Nearby(context.Background(), 45.5017, -73.5673, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Callsign != "CRQ1134" {
		t.Fatalf("got = %+v", got)
	}
}

func TestNearbySendsOptionalAPIKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "test-key" {
			t.Errorf("X-API-Key = %q", r.Header.Get("X-API-Key"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ac": []any{}, "total": 0})
	}))
	defer srv.Close()
	c := New()
	c.BaseURL = srv.URL
	c.APIKey = "test-key"
	c.MinInterval = time.Millisecond
	if _, err := c.Nearby(context.Background(), 45.5017, -73.5673, 25); err != nil {
		t.Fatal(err)
	}
}
