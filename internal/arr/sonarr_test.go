package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
)

func TestSonarrFetchCalendar(t *testing.T) {
	air := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v5/system/status":
			w.WriteHeader(http.StatusNotFound)
		case "/api/v3/system/status":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"appName":"Sonarr","instanceName":"Sonarr","version":"4.0.0.0"}`))
		case "/api/v3/calendar":
			if r.Header.Get("X-Api-Key") != "key" {
				t.Fatal("missing api key")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{
				"title": "Pilot",
				"seasonNumber": 1,
				"episodeNumber": 1,
				"airDate": "2026-12-01",
				"airDateUtc": "` + air.Format(time.RFC3339Nano) + `",
				"hasFile": false,
				"monitored": true,
				"id": 42,
				"seriesId": 7,
				"series": {
					"id": 7,
					"title": "Test Show",
					"titleSlug": "test-show",
					"tmdbId": 123,
					"tvdbId": 456,
					"images": [{"coverType": "poster", "remoteUrl": "https://example.com/poster.jpg"}]
				}
			}]`))
		default:
			t.Fatalf("path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	client := NewClient()
	client.HTTP = srv.Client()
	src := NewSonarr(client, config.Instance{
		Enabled:     true,
		DisplayName: "Test Sonarr",
		BaseURL:     srv.URL,
		APIKey:      "key",
		ID:          "sonarr-0",
	})
	start := air.Add(-24 * time.Hour)
	end := air.Add(24 * time.Hour)
	items, err := src.FetchCalendar(context.Background(), start, end, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items: %+v", items)
	}
	if items[0].AirDate != "2026-12-01" {
		t.Fatalf("air_date: %s", items[0].AirDate)
	}
	if items[0].TmdbID != 123 {
		t.Fatalf("tmdb: %d", items[0].TmdbID)
	}
}