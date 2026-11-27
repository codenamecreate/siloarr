package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codenamefez/siloarr/internal/config"
)

func TestSonarrFetchCalendar(t *testing.T) {
	air := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/calendar" {
			t.Fatalf("path %s", r.URL.Path)
		}
		if r.Header.Get("X-Api-Key") != "key" {
			t.Fatal("missing api key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"title": "Pilot",
			"seasonNumber": 1,
			"episodeNumber": 1,
			"airDateUtc": "` + air.Format(time.RFC3339Nano) + `",
			"hasFile": false,
			"monitored": true,
			"id": 42,
			"seriesId": 7,
			"series": {
				"id": 7,
				"title": "Test Show",
				"titleSlug": "test-show",
				"images": [{"coverType": "poster", "remoteUrl": "https://example.com/poster.jpg"}]
			}
		}]`))
	}))
	defer srv.Close()

	client := NewClient()
	client.HTTP = srv.Client()
	src := &Sonarr{
		client: client,
		inst: config.Instance{
			Enabled:     true,
			DisplayName: "Test Sonarr",
			BaseURL:     srv.URL,
			APIKey:      "key",
		},
	}
	start := air.Add(-24 * time.Hour)
	end := air.Add(24 * time.Hour)
	items, err := src.FetchCalendar(context.Background(), start, end, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("items: %+v", items)
	}
	if items[0].Kind != "episode" || items[0].Title != "Test Show" {
		t.Fatalf("item: %+v", items[0])
	}
	if items[0].PosterURL == "" {
		t.Fatal("expected poster url")
	}
	if items[0].Status != StatusMissing {
		t.Fatalf("status: %s", items[0].Status)
	}
	if items[0].ArrURL != srv.URL+"/series/test-show" {
		t.Fatalf("arr url: %s", items[0].ArrURL)
	}
}