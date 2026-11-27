package arr

import (
	"context"
	"time"

	"github.com/codenamefez/siloarr/internal/config"
)

type Sonarr struct {
	client *Client
	inst   config.Instance
}

func (s *Sonarr) Name() string {
	if s.inst.DisplayName != "" {
		return s.inst.DisplayName
	}
	return "Sonarr"
}

type sonarrSeries struct {
	ID        int              `json:"id"`
	Title     string           `json:"title"`
	TitleSlug string           `json:"titleSlug"`
	Images    []imageResource  `json:"images"`
}

type sonarrEpisode struct {
	ID            int           `json:"id"`
	SeriesID      int           `json:"seriesId"`
	Title         string        `json:"title"`
	SeasonNumber  int           `json:"seasonNumber"`
	EpisodeNumber int           `json:"episodeNumber"`
	AirDateUtc    *time.Time    `json:"airDateUtc"`
	HasFile       bool          `json:"hasFile"`
	Monitored     bool          `json:"monitored"`
	Series        *sonarrSeries `json:"series"`
}

func (s *Sonarr) FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error) {
	body, err := s.client.GetCalendar(ctx, s.inst.BaseURL, s.inst.APIKey, start, end, includeUnmonitored, true)
	if err != nil {
		return nil, err
	}
	var episodes []sonarrEpisode
	if err := DecodeJSON(body, &episodes); err != nil {
		return nil, err
	}

	out := make([]Item, 0, len(episodes))
	for _, ep := range episodes {
		if ep.AirDateUtc == nil {
			continue
		}
		seriesTitle := ""
		var poster string
		var seriesID int
		var titleSlug string
		if ep.Series != nil {
			seriesTitle = ep.Series.Title
			poster = pickPoster(ep.Series.Images)
			seriesID = ep.Series.ID
			titleSlug = ep.Series.TitleSlug
		}
		if seriesID == 0 {
			seriesID = ep.SeriesID
		}
		title := seriesTitle
		if title == "" {
			title = ep.Title
		}
		season := ep.SeasonNumber
		episode := ep.EpisodeNumber
		out = append(out, Item{
			Kind:          "episode",
			Title:         title,
			SeriesTitle:   seriesTitle,
			EpisodeTitle:  ep.Title,
			SeasonNumber:  &season,
			EpisodeNumber: &episode,
			AirAt:         ep.AirDateUtc.UTC(),
			AirDate:       ep.AirDateUtc.UTC().Format("2006-01-02"),
			Monitored:     ep.Monitored,
			HasFile:       ep.HasFile,
			Status:        StatusLabel(ep.Monitored, ep.HasFile),
			Source:        s.Name(),
			ArrApp:        "sonarr",
			ArrURL:        SonarrSeriesURL(s.inst.BaseURL, titleSlug, seriesID),
			SeriesID:      seriesID,
			EpisodeID:     ep.ID,
			PosterURL:     poster,
		})
	}
	return out, nil
}