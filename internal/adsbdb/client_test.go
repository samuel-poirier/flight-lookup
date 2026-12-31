package adsbdb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestLookupParsesRoute(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callsign/ACA871" {
			t.Errorf("path = %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"response": map[string]any{
				"flightroute": map[string]any{
					"callsign":      "ACA871",
					"callsign_icao": "ACA871",
					"callsign_iata": "AC871",
					"airline": map[string]any{
						"name": "Air Canada", "icao": "ACA", "iata": "AC",
					},
					"origin": map[string]any{
						"iata_code": "YUL", "icao_code": "CYUL", "municipality": "Montréal", "name": "Montréal–Trudeau",
					},
					"destination": map[string]any{
						"iata_code": "CDG", "icao_code": "LFPG", "municipality": "Paris", "name": "Charles de Gaulle",
					},
				},
			},
		})
	}))
	defer srv.Close()

	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	got, err := c.Lookup(context.Background(), "aca871")
	if err != nil {
		t.Fatal(err)
	}
	if got.CallsignIATA != "AC871" || got.AirlineIATA != "AC" || got.OriginIATA != "YUL" || got.DestIATA != "CDG" {
		t.Fatalf("route = %+v", got)
	}
}

func TestLookupUnknownCallsign(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"response":"unknown callsign"}`))
	}))
	defer srv.Close()
	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	_, err := c.Lookup(context.Background(), "ZZZ999")
	if err != ErrNotFound {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestLookupUsesMemoryAndDiskCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"response": map[string]any{
				"flightroute": map[string]any{
					"callsign": "ACA871", "callsign_iata": "AC871",
					"airline":     map[string]any{"name": "Air Canada", "iata": "AC", "icao": "ACA"},
					"origin":      map[string]any{"iata_code": "YUL"},
					"destination": map[string]any{"iata_code": "CDG"},
				},
			},
		})
	}))
	defer srv.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "routes.json")
	c := New()
	c.BaseURL = srv.URL
	c.MinInterval = time.Millisecond
	c.CachePath = path
	if _, err := c.Lookup(context.Background(), "ACA871"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Lookup(context.Background(), "ACA871"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1 after memory cache", hits.Load())
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("expected disk cache file")
	}

	c2 := New()
	c2.BaseURL = srv.URL
	c2.MinInterval = time.Millisecond
	c2.CachePath = path
	got, err := c2.Lookup(context.Background(), "ACA871")
	if err != nil {
		t.Fatal(err)
	}
	if got.DestIATA != "CDG" {
		t.Fatalf("disk cache route = %+v", got)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want disk cache to avoid a second fetch", hits.Load())
	}
}
