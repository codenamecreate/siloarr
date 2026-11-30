package arr

import (
	"context"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
)

// Source fetches calendar items from one *arr instance.
type Source interface {
	Name() string
	InstanceID() string
	FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error)
}

// ExtendedSource adds queue, wanted, and health.
type ExtendedSource interface {
	Source
	FetchQueue(ctx context.Context) ([]QueueRecord, error)
	FetchWanted(ctx context.Context) ([]WantedItem, error)
	FetchHealth(ctx context.Context) (HealthReport, error)
}

// Registry lists active sources from settings.
func Registry(settings config.Settings, client *Client) []Source {
	var out []Source
	for _, inst := range settings.SonarrSources() {
		out = append(out, NewSonarr(client, inst))
	}
	for _, inst := range settings.RadarrSources() {
		instCopy := inst
		out = append(out, &Radarr{client: client, inst: instCopy})
	}
	return out
}

// ExtendedRegistry lists sources that support queue/wanted/health.
func ExtendedRegistry(settings config.Settings, client *Client) []ExtendedSource {
	var out []ExtendedSource
	for _, inst := range settings.SonarrSources() {
		out = append(out, NewSonarr(client, inst))
	}
	for _, inst := range settings.RadarrSources() {
		instCopy := inst
		out = append(out, &Radarr{client: client, inst: instCopy})
	}
	return out
}