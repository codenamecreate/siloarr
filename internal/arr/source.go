package arr

import (
	"context"
	"time"

	"github.com/codenamefez/siloarr/internal/config"
)

// Source fetches calendar items from one *arr instance.
type Source interface {
	Name() string
	FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error)
}

// Registry lists active sources from settings.
func Registry(settings config.Settings, client *Client) []Source {
	var out []Source
	if settings.Sonarr.Enabled && settings.Sonarr.BaseURL != "" && settings.Sonarr.APIKey != "" {
		out = append(out, &Sonarr{client: client, inst: settings.Sonarr})
	}
	if settings.Radarr.Enabled && settings.Radarr.BaseURL != "" && settings.Radarr.APIKey != "" {
		out = append(out, &Radarr{client: client, inst: settings.Radarr})
	}
	return out
}