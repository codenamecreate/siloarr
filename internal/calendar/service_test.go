package calendar

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/config"
)

func TestServiceFetchMergesSources(t *testing.T) {
	sonarrTime := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	sonarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"title":"Ep","seasonNumber":1,"episodeNumber":1,"airDateUtc":"` + sonarrTime.Format(time.RFC3339Nano) + `","series":{"title":"Show"}}]`))
	}))
	defer sonarr.Close()

	radarrTime := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	radarr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"title":"Film","digitalRelease":"` + radarrTime.Format(time.RFC3339Nano) + `"}]`))
	}))
	defer radarr.Close()

	store := config.NewStore()
	sonarrCfg, _ := structpb.NewStruct(map[string]any{
		"enabled": true, "base_url": sonarr.URL, "api_key": "k", "display_name": "S",
	})
	radarrCfg, _ := structpb.NewStruct(map[string]any{
		"enabled": true, "base_url": radarr.URL, "api_key": "k", "display_name": "R",
	})
	if err := store.Apply([]*pluginv1.ConfigEntry{
		{Key: config.KeySonarr, Value: sonarrCfg},
		{Key: config.KeyRadarr, Value: radarrCfg},
	}); err != nil {
		t.Fatal(err)
	}

	client := arr.NewClient()
	svc := &Service{Store: store, Client: client}

	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	res := svc.Fetch(context.Background(), start, end)
	if len(res.Events) < 2 {
		t.Fatalf("events: %+v", res.Events)
	}
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %+v", res.Errors)
	}
}