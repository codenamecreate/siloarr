package arr

import "testing"

func TestSonarrSeriesURL(t *testing.T) {
	if got := SonarrSeriesURL("http://sonarr:8989/", "my-show", 12); got != "http://sonarr:8989/series/my-show" {
		t.Fatalf("slug: %s", got)
	}
	if got := SonarrSeriesURL("http://sonarr:8989", "", 12); got != "http://sonarr:8989/series/12" {
		t.Fatalf("id: %s", got)
	}
}

func TestRadarrMovieURL(t *testing.T) {
	if got := RadarrMovieURL("http://radarr:7878", "603-matrix", 5); got != "http://radarr:7878/movie/603-matrix" {
		t.Fatalf("slug: %s", got)
	}
}