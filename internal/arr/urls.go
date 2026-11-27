package arr

import (
	"strconv"
	"strings"
)

// SonarrSeriesURL opens the series in the Sonarr web UI.
func SonarrSeriesURL(baseURL, titleSlug string, seriesID int) string {
	base := strings.TrimRight(baseURL, "/")
	if titleSlug != "" {
		return base + "/series/" + titleSlug
	}
	if seriesID > 0 {
		return base + "/series/" + strconv.Itoa(seriesID)
	}
	return base + "/series"
}

// RadarrMovieURL opens the movie in the Radarr web UI.
func RadarrMovieURL(baseURL, titleSlug string, movieID int) string {
	base := strings.TrimRight(baseURL, "/")
	if titleSlug != "" {
		return base + "/movie/" + titleSlug
	}
	if movieID > 0 {
		return base + "/movie/" + strconv.Itoa(movieID)
	}
	return base + "/movie"
}