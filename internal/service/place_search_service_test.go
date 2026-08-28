package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"petunia/internal/dto"
)

func TestPlaceSearchServiceSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("q"); got != "Central Park" {
			t.Errorf("query = %q, want %q", got, "Central Park")
		}
		if got := r.URL.Query().Get("format"); got != "jsonv2" {
			t.Errorf("format = %q, want jsonv2", got)
		}
		if got := r.URL.Query().Get("limit"); got != "5" {
			t.Errorf("limit = %q, want 5", got)
		}
		if got := r.Header.Get("User-Agent"); got != "Petunia test" {
			t.Errorf("User-Agent = %q, want Petunia test", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"place_id":123,"display_name":"Central Park, New York","lat":"40.78","lon":"-73.96","type":"park","category":"leisure"}]`))
	}))
	defer server.Close()

	svc := &placeSearchService{
		client:    server.Client(),
		endpoint:  server.URL,
		userAgent: "Petunia test",
	}

	results, err := svc.Search(context.Background(), " Central Park ")
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}
	want := []dto.PlaceSearchResult{{
		PlaceID:     123,
		DisplayName: "Central Park, New York",
		Lat:         "40.78",
		Lon:         "-73.96",
		Type:        "park",
		Category:    "leisure",
	}}
	if len(results) != len(want) || results[0] != want[0] {
		t.Fatalf("Search returned %#v, want %#v", results, want)
	}
}

func TestPlaceSearchServiceRejectsProviderError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	svc := &placeSearchService{
		client:   server.Client(),
		endpoint: server.URL,
	}
	if _, err := svc.Search(context.Background(), "Rome"); err == nil {
		t.Fatal("Search returned no error for a provider failure")
	}
}
