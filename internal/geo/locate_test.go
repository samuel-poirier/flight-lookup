package geo

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDetectParsesIPWho(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true, "city": "Montréal", "region_code": "QC",
			"latitude": 45.5017, "longitude": -73.5673,
		})
	}))
	defer srv.Close()
	l := NewLocator()
	l.IPURL = srv.URL
	got, err := l.Detect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "Montréal, QC" || got.Lat != 45.5017 {
		t.Fatalf("place = %+v", got)
	}
}

func TestDetectFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "message": "reserved range"})
	}))
	defer srv.Close()
	l := NewLocator()
	l.IPURL = srv.URL
	if _, err := l.Detect(context.Background()); err == nil {
		t.Fatal("expected detect failure")
	}
}

func TestGeocodeCity(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("name") != "Montréal, QC" {
			t.Errorf("name = %s", r.URL.Query().Get("name"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{
				{"name": "Montréal", "admin1": "Quebec", "latitude": 45.50884, "longitude": -73.58781},
			},
		})
	}))
	defer srv.Close()
	l := NewLocator()
	l.GeocodeURL = srv.URL
	got, err := l.GeocodeCity(context.Background(), "Montréal, QC")
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "Montréal, Quebec" {
		t.Fatalf("label = %q", got.Label)
	}
}
