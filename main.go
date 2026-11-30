// Command siloarr implements a Silo plugin that surfaces Sonarr and Radarr calendars.
package main

import (
	"context"
	_ "embed"
	"time"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/cache"
	"github.com/codenamecreate/siloarr/internal/calendar"
	"github.com/codenamecreate/siloarr/internal/checks"
	"github.com/codenamecreate/siloarr/internal/config"
	"github.com/codenamecreate/siloarr/internal/digest"
	"github.com/codenamecreate/siloarr/internal/httpapi"
	"github.com/codenamecreate/siloarr/internal/scheduled"
)

var version string

//go:embed manifest.json
var manifestJSON []byte

func main() {
	store := config.NewStore()
	client := arr.NewClient()
	memCache := cache.NewStore(2 * time.Minute)

	cal := &calendar.Service{Store: store, Client: client, Cache: memCache}
	dig := &digest.Service{Calendar: cal, Store: store, Cache: memCache}

	api := &httpapi.Server{
		Calendar: cal,
		Digest:   dig,
		Store:    store,
		Client:   client,
		Cache:    memCache,
	}

	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		HttpRoutes:    api,
		ScheduledTask: &scheduled.Server{Digest: dig, Cache: memCache},
	}, runtime.WithConfigure(func(ctx context.Context, entries []*pluginv1.ConfigEntry) error {
		if err := store.Apply(entries); err != nil {
			return err
		}
		settings := store.Get()
		memCache.SetTTL(time.Duration(settings.Options.CacheTTLSeconds) * time.Second)
		memCache.Flush()
		return nil
	}), runtime.WithConfigurationChecks(&checks.Server{Client: client}))
}