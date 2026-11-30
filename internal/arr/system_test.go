package arr

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPingRejectsWrongApp(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"appName":"Radarr","instanceName":"Radarr","version":"5.0.0"}`))
	}))
	defer srv.Close()
	c := NewClient()
	c.HTTP = srv.Client()
	_, err := c.Ping(context.Background(), srv.URL, "key", "sonarr")
	if err == nil {
		t.Fatal("expected app mismatch error")
	}
}

func TestSonarrAPIPrefixV5(t *testing.T) {
	if SonarrAPIPrefix("5.0.0.0") != "/api/v5" {
		t.Fatal("expected v5")
	}
	if SonarrAPIPrefix("4.0.0.0") != "/api/v3" {
		t.Fatal("expected v3")
	}
}