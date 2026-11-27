// Command siloarr implements a Silo plugin that surfaces Sonarr and Radarr calendars.
package main

import (
	"context"
	_ "embed"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/codenamefez/siloarr/internal/arr"
	"github.com/codenamefez/siloarr/internal/calendar"
	"github.com/codenamefez/siloarr/internal/checks"
	"github.com/codenamefez/siloarr/internal/config"
	"github.com/codenamefez/siloarr/internal/httpapi"
)

var version string

//go:embed manifest.json
var manifestJSON []byte

func main() {
	store := config.NewStore()
	client := arr.NewClient()
	cal := &calendar.Service{Store: store, Client: client}

	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		HttpRoutes: &httpapi.Server{Calendar: cal, Store: store},
	}, runtime.WithConfigure(func(ctx context.Context, entries []*pluginv1.ConfigEntry) error {
		return store.Apply(entries)
	}), runtime.WithConfigurationChecks(&checks.Server{Client: client}))
}