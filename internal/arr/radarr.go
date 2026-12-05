package arr

import (
	"context"
	"fmt"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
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

func (r *Radarr) InstanceID() string { return r.inst.ID }

type radarrMovie struct {
	ID              int             `json:"id"`
	Title           string          `json:"title"`
	TitleSlug       string          `json:"titleSlug"`
	InCinemas       *time.Time      `json:"inCinemas"`
	PhysicalRelease *time.Time      `json:"physicalRelease"`
	DigitalRelease  *time.Time      `json:"digitalRelease"`
	HasFile         bool            `json:"hasFile"`
	Monitored       bool            `json:"monitored"`
	Images          []imageResource `json:"images"`
	TmdbID          int             `json:"tmdbId"`
	ImdbID          string          `json:"imdbId"`
}

func (r *Radarr) FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error) {
	body, err := r.client.GetCalendar(ctx, r.inst.BaseURL, r.inst.APIKey, "/api/v3", start, end, includeUnmonitored, false, false)
	if err != nil {
		return nil, err
	}
	var movies []radarrMovie
	if err := DecodeJSON(body, &movies); err != nil {
		return nil, err
	}

	startDate := start.Format("2006-01-02")
	endDate := end.Format("2006-01-02")

	out := make([]Item, 0, len(movies)*2)
	for _, m := range movies {
		releases := []struct {
			date *time.Time
			kind string
		}{
			{m.InCinemas, "cinema"},
			{m.DigitalRelease, "digital"},
			{m.PhysicalRelease, "physical"},
		}
		for _, rel := range releases {
			if rel.date == nil {
				continue
			}
			local := rel.date.Local()
			day := local.Format("2006-01-02")
			if day < startDate || day > endDate {
				continue
			}
			poster := pickPoster(m.Images)
			item := Item{
				Kind:        "movie",
				Title:       m.Title,
				AirAt:       local,
				AirDate:     day,
				ReleaseType: rel.kind,
				Monitored:   m.Monitored,
				HasFile:     m.HasFile,
				Status:      StatusLabel(m.Monitored, m.HasFile),
				Source:      r.Name(),
				InstanceID:  r.InstanceID(),
				ArrApp:      "radarr",
				ArrURL:      RadarrMovieURL(r.inst.BaseURL, m.TitleSlug, m.ID),
				MovieID:     m.ID,
				TmdbID:      m.TmdbID,
				ImdbID:      m.ImdbID,
				PosterURL:   poster,
			}
			item.PosterProxy = PosterProxyPath("radarr", r.InstanceID(), poster)
			out = append(out, item)
		}
	}
	return out, nil
}

func (r *Radarr) FetchWanted(ctx context.Context) ([]WantedItem, error) {
	var payload struct {
		Records []radarrWantedRecord `json:"records"`
	}
	if err := r.client.GetJSON(ctx, r.inst.BaseURL, r.inst.APIKey, "/api/v3/wanted/missing?page=1&pageSize=100&monitored=true", &payload); err != nil {
		return nil, err
	}
	out := make([]WantedItem, 0, len(payload.Records))
	for _, m := range payload.Records {
		out = append(out, WantedItem{
			ID:         m.ID,
			Title:      m.Title,
			Source:     r.Name(),
			InstanceID: r.InstanceID(),
			ArrApp:     "radarr",
			ArrURL:     RadarrMovieURL(r.inst.BaseURL, m.TitleSlug, m.ID),
			TmdbID:     m.TmdbID,
		})
	}
	return out, nil
}

func (r *Radarr) FetchQueue(ctx context.Context) ([]QueueRecord, error) {
	records, err := r.client.GetQueue(ctx, r.inst.BaseURL, r.inst.APIKey, "/api/v3")
	if err != nil {
		return nil, err
	}
	for i := range records {
		records[i].Source = r.Name()
		records[i].InstanceID = r.InstanceID()
		records[i].ArrApp = "radarr"
		records[i].TrackedPct = records[i].ProgressPercent()
	}
	return records, nil
}

func (r *Radarr) FetchHealth(ctx context.Context) (HealthReport, error) {
	issues, err := r.client.GetHealth(ctx, r.inst.BaseURL, r.inst.APIKey, "/api/v3")
	if err != nil {
		return HealthReport{Source: r.Name(), InstanceID: r.InstanceID(), ArrApp: "radarr", Error: err.Error()}, err
	}
	ok := len(issues) == 0
	for _, iss := range issues {
		if iss.Type == "error" {
			ok = false
			break
		}
	}
	return HealthReport{
		Source:     r.Name(),
		InstanceID: r.InstanceID(),
		ArrApp:     "radarr",
		OK:         ok,
		Issues:     issues,
	}, nil
}

// RadarrMovieURL builds a UI deep link.
func RadarrMovieURL(base, slug string, id int) string {
	if slug != "" {
		return fmt.Sprintf("%s/movie/%s", trimURL(base), slug)
	}
	return fmt.Sprintf("%s/movie/%d", trimURL(base), id)
}