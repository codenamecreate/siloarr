package arr

import "time"

// Item is a single normalized calendar row from any *arr source.
type Item struct {
	Kind          string `json:"kind"`
	Title         string `json:"title"`
	SeriesTitle   string `json:"series_title,omitempty"`
	EpisodeTitle  string `json:"episode_title,omitempty"`
	SeasonNumber  *int   `json:"season_number,omitempty"`
	EpisodeNumber *int   `json:"episode_number,omitempty"`
	AirAt         time.Time
	AirDate       string `json:"air_date"`
	Monitored     bool   `json:"monitored"`
	HasFile       bool   `json:"has_file"`
	Status        string `json:"status"`
	Source        string `json:"source"`
	ArrApp        string `json:"arr_app,omitempty"`
	ArrURL        string `json:"arr_url,omitempty"`
	SeriesID      int    `json:"series_id,omitempty"`
	EpisodeID     int    `json:"episode_id,omitempty"`
	MovieID       int    `json:"movie_id,omitempty"`
	PosterURL     string `json:"poster_url,omitempty"`
}

// SourceError records a failed upstream without aborting other sources.
type SourceError struct {
	Source  string `json:"source"`
	Message string `json:"message"`
}