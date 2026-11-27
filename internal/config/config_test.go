package config_test

import (
	"testing"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"google.golang.org/protobuf/types/known/structpb"

	"github.com/codenamefez/siloarr/internal/config"
)

func TestApplyRoundTrip(t *testing.T) {
	sonarr, _ := structpb.NewStruct(map[string]any{
		"enabled":      true,
		"display_name": "HD Sonarr",
		"base_url":     "http://sonarr:8989",
		"api_key":      "secret",
	})
	opts, _ := structpb.NewStruct(map[string]any{
		"horizon_days":         21,
		"include_unmonitored":  true,
	})

	store := config.NewStore()
	err := store.Apply([]*pluginv1.ConfigEntry{
		{Key: config.KeySonarr, Value: sonarr},
		{Key: config.KeyOptions, Value: opts},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := store.Get()
	if !got.Sonarr.Enabled || got.Sonarr.BaseURL != "http://sonarr:8989" {
		t.Fatalf("sonarr: %+v", got.Sonarr)
	}
	if got.Options.HorizonDays != 21 || !got.Options.IncludeUnmonitored {
		t.Fatalf("options: %+v", got.Options)
	}
}