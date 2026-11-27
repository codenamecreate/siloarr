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
	Title  string           `json:"title"`
	Images []imageResource  `json:"images"`
}

type sonarrEpisode struct {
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
		if ep.Series != nil {
			seriesTitle = ep.Series.Title
			poster = pickPoster(ep.Series.Images)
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
			Source:        s.Name(),
			PosterURL:     poster,
		})
	}
	return out, nil
}