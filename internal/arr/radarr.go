package arr

import (
	"context"
	"time"

	"github.com/codenamefez/siloarr/internal/config"
)

type Radarr struct {
	client *Client
	inst   config.Instance
}

func (r *Radarr) Name() string {
	if r.inst.DisplayName != "" {
		return r.inst.DisplayName
	}
	return "Radarr"
}

type radarrMovie struct {
	Title           string          `json:"title"`
	InCinemas       *time.Time      `json:"inCinemas"`
	PhysicalRelease *time.Time      `json:"physicalRelease"`
	DigitalRelease  *time.Time      `json:"digitalRelease"`
	HasFile         bool            `json:"hasFile"`
	Monitored       bool            `json:"monitored"`
	Images          []imageResource `json:"images"`
}

func (r *Radarr) FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error) {
	body, err := r.client.GetCalendar(ctx, r.inst.BaseURL, r.inst.APIKey, start, end, includeUnmonitored, false)
	if err != nil {
		return nil, err
	}
	var movies []radarrMovie
	if err := DecodeJSON(body, &movies); err != nil {
		return nil, err
	}

	out := make([]Item, 0, len(movies))
	for _, m := range movies {
		air := firstReleaseDate(m)
		if air == nil {
			continue
		}
		out = append(out, Item{
			Kind:      "movie",
			Title:     m.Title,
			AirAt:     air.UTC(),
			AirDate:   air.UTC().Format("2006-01-02"),
			Monitored: m.Monitored,
			HasFile:   m.HasFile,
			Source:    r.Name(),
			PosterURL: pickPoster(m.Images),
		})
	}
	return out, nil
}

func firstReleaseDate(m radarrMovie) *time.Time {
	if m.DigitalRelease != nil {
		return m.DigitalRelease
	}
	if m.PhysicalRelease != nil {
		return m.PhysicalRelease
	}
	return m.InCinemas
}