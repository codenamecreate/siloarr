package arr

import "testing"

func TestPosterProxyPath(t *testing.T) {
	got := PosterProxyPath("sonarr", "sonarr-0", "/api/v3/mediacover/1/poster.jpg")
	if got == "" {
		t.Fatal("expected proxy path")
	}
	if got[:len("api/mediacover/")] != "api/mediacover/" {
		t.Fatalf("path: %s", got)
	}
	if PosterProxyPath("sonarr", "x", "https://cdn.example/p.jpg") != "" {
		t.Fatal("remote url should not proxy")
	}
}