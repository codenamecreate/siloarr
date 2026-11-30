package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
)

func TestRadarrFetchCalendar(t *testing.T) {
	cinema := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	digital := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"id": 9,
			"title": "Example Movie",
			"digitalRelease": "` + digital.Format(time.RFC3339Nano) + `",
			"inCinemas": "` + cinema.Format(time.RFC3339Nano) + `",
			"hasFile": true,
			"monitored": true,
			"tmdbId": 99,
			"images": []
		}]`))
	}))
	defer srv.Close()

	client := NewClient()
	client.HTTP = srv.Client()
	src := &Radarr{
		client: client,
		inst: config.Instance{
			DisplayName: "Movies",
			BaseURL:     srv.URL,
			APIKey:      "key",
			ID:          "radarr-0",
		},
	}
	items, err := src.FetchCalendar(context.Background(), cinema.Add(-time.Hour), digital.Add(time.Hour), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %+v", items)
	}
}