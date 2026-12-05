package arr

// WantedPage is a page from /wanted/missing.
type WantedPage struct {
	Page          int          `json:"page"`
	PageSize      int          `json:"pageSize"`
	TotalRecords  int          `json:"totalRecords"`
	Records       []WantedItem `json:"records"`
}

// WantedItem is a monitored missing title.
type WantedItem struct {
	ID            int    `json:"id"`
	Title         string `json:"title"`
	SeriesTitle   string `json:"series_title,omitempty"`
	SeasonNumber  *int   `json:"season_number,omitempty"`
	EpisodeNumber *int   `json:"episode_number,omitempty"`
	AirDate       string `json:"air_date,omitempty"`
	Source        string `json:"source,omitempty"`
	InstanceID    string `json:"instance_id,omitempty"`
	ArrApp        string `json:"arr_app,omitempty"`
	ArrURL        string `json:"arr_url,omitempty"`
	TmdbID        int    `json:"tmdb_id,omitempty"`
	TvdbID        int    `json:"tvdb_id,omitempty"`
}

type sonarrWantedRecord struct {
	ID            int    `json:"id"`
	SeriesID      int    `json:"seriesId"`
	SeasonNumber  int    `json:"seasonNumber"`
	EpisodeNumber int    `json:"episodeNumber"`
	Title         string `json:"title"`
	AirDate       string `json:"airDate"`
	Series        *struct {
		ID        int    `json:"id"`
		Title     string `json:"title"`
		TitleSlug string `json:"titleSlug"`
		TvdbID    int    `json:"tvdbId"`
		TmdbID    int    `json:"tmdbId"`
	} `json:"series"`
}

type radarrWantedRecord struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	TitleSlug string `json:"titleSlug"`
	TmdbID    int    `json:"tmdbId"`
	ImdbID    string `json:"imdbId"`
}