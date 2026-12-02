package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetCalendarSonarrV5UsesSubresourceEnums(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v5/calendar" {
			t.Fatalf("path %s", r.URL.Path)
		}
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer srv.Close()

	c := NewClient()
	c.HTTP = srv.Client()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	_, err := c.GetCalendar(context.Background(), srv.URL, "key", "/api/v5", start, end, false, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gotQuery, "includeSubresources=true") {
		t.Fatalf("must not send boolean true: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "includeSubresources=series") || !strings.Contains(gotQuery, "includeSubresources=images") {
		t.Fatalf("expected series+images subresources: %s", gotQuery)
	}
	if !strings.Contains(gotQuery, "includeUnmonitored=") {
		t.Fatalf("v5 should use includeUnmonitored: %s", gotQuery)
	}
}