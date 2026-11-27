package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/codenamefez/siloarr/internal/config"
)

func TestRadarrFetchCalendar(t *testing.T) {
	air := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"title": "Example Movie",
			"digitalRelease": "` + air.Format(time.RFC3339Nano) + `",
			"hasFile": true,
			"monitored": true,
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
		},
	}
	items, err := src.FetchCalendar(context.Background(), air.Add(-time.Hour), air.Add(time.Hour), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Kind != "movie" {
		t.Fatalf("items: %+v", items)
	}
}