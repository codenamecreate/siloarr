package arr

import (
	"context"
	"time"

	"github.com/codenamecreate/siloarr/internal/config"
)

type Sonarr struct {
	client     *Client
	inst       config.Instance
	apiPrefix  string
	sonarrV5   bool
}

func (s *Sonarr) Name() string {
	if s.inst.DisplayName != "" {
		return s.inst.DisplayName
	}
	return "Sonarr"
}

func (s *Sonarr) InstanceID() string { return s.inst.ID }

func NewSonarr(client *Client, inst config.Instance) *Sonarr {
	s := &Sonarr{client: client, inst: inst, apiPrefix: "/api/v3"}
	return s
}

func (s *Sonarr) ensureVersion(ctx context.Context) {
	if s.apiPrefix != "" && s.inst.BaseURL != "" {
		// lazy; Ping may have set prefix elsewhere — default v3 until status known
	}
	st, err := s.client.GetSystemStatus(ctx, s.inst.BaseURL, s.inst.APIKey)
	if err == nil {
		s.apiPrefix = st.APIPrefix
		if st.APIPrefix == "/api/v5" {
			s.sonarrV5 = true
		}
	}
}

type sonarrSeries struct {
	ID        int             `json:"id"`
	Title     string          `json:"title"`
	TitleSlug string          `json:"titleSlug"`
	TvdbID    int             `json:"tvdbId"`
	TmdbID    int             `json:"tmdbId"`
	ImdbID    string          `json:"imdbId"`
	Images    []imageResource `json:"images"`
}

type sonarrEpisode struct {
	ID            int           `json:"id"`
	SeriesID      int           `json:"seriesId"`
	Title         string        `json:"title"`
	SeasonNumber  int           `json:"seasonNumber"`
	EpisodeNumber int           `json:"episodeNumber"`
	AirDate       string        `json:"airDate"`
	AirDateUtc    *time.Time    `json:"airDateUtc"`
	HasFile       bool          `json:"hasFile"`
	Monitored     bool          `json:"monitored"`
	Series        *sonarrSeries `json:"series"`
}

func (s *Sonarr) FetchCalendar(ctx context.Context, start, end time.Time, includeUnmonitored bool) ([]Item, error) {
	s.ensureVersion(ctx)
	body, err := s.client.GetCalendar(ctx, s.inst.BaseURL, s.inst.APIKey, s.apiPrefix, start, end, includeUnmonitored, true, s.sonarrV5)
	if err != nil {
		return nil, err
	}
	var episodes []sonarrEpisode
	if err := DecodeJSON(body, &episodes); err != nil {
		return nil, err
	}

	startDate := start.Format("2006-01-02")
	endDate := end.Format("2006-01-02")

	out := make([]Item, 0, len(episodes))
	for _, ep := range episodes {
		day := ep.AirDate
		if day == "" && ep.AirDateUtc != nil {
			day = ep.AirDateUtc.Local().Format("2006-01-02")
		}
		if day == "" {
			continue
		}
		if day < startDate || day > endDate {
			continue
		}
		var airAt time.Time
		var airTimeLocal string
		if ep.AirDateUtc != nil {
			local := ep.AirDateUtc.Local()
			airAt = local
			airTimeLocal = local.Format(time.Kitchen)
		} else {
			parsed, err := time.Parse("2006-01-02", day)
			if err == nil {
				airAt = parsed
			}
		}
		seriesTitle := ""
		var poster string
		var seriesID int
		var titleSlug string
		var tvdbID, tmdbID int
		var imdbID string
		if ep.Series != nil {
			seriesTitle = ep.Series.Title
			poster = pickPoster(ep.Series.Images)
			seriesID = ep.Series.ID
			titleSlug = ep.Series.TitleSlug
			tvdbID = ep.Series.TvdbID
			tmdbID = ep.Series.TmdbID
			imdbID = ep.Series.ImdbID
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
		item := Item{
			Kind:          "episode",
			Title:         title,
			SeriesTitle:   seriesTitle,
			EpisodeTitle:  ep.Title,
			SeasonNumber:  &season,
			EpisodeNumber: &episode,
			AirAt:         airAt,
			AirDate:       day,
			AirTimeLocal:  airTimeLocal,
			Monitored:     ep.Monitored,
			HasFile:       ep.HasFile,
			Status:        StatusLabel(ep.Monitored, ep.HasFile),
			Source:        s.Name(),
			InstanceID:    s.InstanceID(),
			ArrApp:        "sonarr",
			ArrURL:        SonarrSeriesURL(s.inst.BaseURL, titleSlug, seriesID),
			SeriesID:      seriesID,
			EpisodeID:     ep.ID,
			TvdbID:        tvdbID,
			TmdbID:        tmdbID,
			ImdbID:        imdbID,
			PosterURL:     poster,
		}
		item.PosterProxy = PosterProxyPath("sonarr", s.InstanceID(), poster)
		out = append(out, item)
	}
	return out, nil
}

func (s *Sonarr) FetchWanted(ctx context.Context) ([]WantedItem, error) {
	s.ensureVersion(ctx)
	var payload struct {
		Records []sonarrWantedRecord `json:"records"`
	}
	if err := s.client.GetJSON(ctx, s.inst.BaseURL, s.inst.APIKey, s.apiPrefix+"/wanted/missing?page=1&pageSize=100&monitored=true", &payload); err != nil {
		return nil, err
	}
	out := make([]WantedItem, 0, len(payload.Records))
	for _, ep := range payload.Records {
		w := WantedItem{
			ID:            ep.ID,
			Title:         ep.Title,
			SeasonNumber:  &ep.SeasonNumber,
			EpisodeNumber: &ep.EpisodeNumber,
			AirDate:       ep.AirDate,
			Source:        s.Name(),
			InstanceID:    s.InstanceID(),
			ArrApp:        "sonarr",
		}
		if ep.Series != nil {
			w.SeriesTitle = ep.Series.Title
			w.ArrURL = SonarrSeriesURL(s.inst.BaseURL, ep.Series.TitleSlug, ep.Series.ID)
			w.TvdbID = ep.Series.TvdbID
			w.TmdbID = ep.Series.TmdbID
		}
		out = append(out, w)
	}
	return out, nil
}

func (s *Sonarr) FetchQueue(ctx context.Context) ([]QueueRecord, error) {
	s.ensureVersion(ctx)
	records, err := s.client.GetQueue(ctx, s.inst.BaseURL, s.inst.APIKey, s.apiPrefix)
	if err != nil {
		return nil, err
	}
	for i := range records {
		records[i].Source = s.Name()
		records[i].InstanceID = s.InstanceID()
		records[i].ArrApp = "sonarr"
		records[i].TrackedPct = records[i].ProgressPercent()
	}
	return records, nil
}

func (s *Sonarr) FetchHealth(ctx context.Context) (HealthReport, error) {
	s.ensureVersion(ctx)
	issues, err := s.client.GetHealth(ctx, s.inst.BaseURL, s.inst.APIKey, s.apiPrefix)
	if err != nil {
		return HealthReport{Source: s.Name(), InstanceID: s.InstanceID(), ArrApp: "sonarr", Error: err.Error()}, err
	}
	ok := len(issues) == 0
	for _, iss := range issues {
		if iss.Type == "error" {
			ok = false
			break
		}
	}
	return HealthReport{
		Source:     s.Name(),
		InstanceID: s.InstanceID(),
		ArrApp:     "sonarr",
		OK:         ok,
		Issues:     issues,
	}, nil
}