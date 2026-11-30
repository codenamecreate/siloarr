package arr

import (
	"net/url"
	"strings"
)

type imageResource struct {
	CoverType string `json:"coverType"`
	URL       string `json:"url"`
	RemoteURL string `json:"remoteUrl"`
}

func pickPoster(images []imageResource) string {
	for _, cover := range []string{"poster", "banner"} {
		if u := firstImageURL(images, cover); u != "" {
			return u
		}
	}
	return ""
}

func firstImageURL(images []imageResource, coverType string) string {
	for _, img := range images {
		if !strings.EqualFold(img.CoverType, coverType) {
			continue
		}
		if img.RemoteURL != "" {
			return img.RemoteURL
		}
		if img.URL != "" {
			return img.URL
		}
	}
	return ""
}

// PosterProxyPath returns a plugin-relative proxy URL when the poster is not public.
func PosterProxyPath(app, instanceID, poster string) string {
	if poster == "" {
		return ""
	}
	if strings.HasPrefix(poster, "http://") || strings.HasPrefix(poster, "https://") {
		return ""
	}
	path := strings.TrimPrefix(poster, "/")
	// Radarr/Sonarr often return /MediaCover/... or api/v3/mediacover/...
	if strings.Contains(strings.ToLower(path), "mediacover") {
		path = extractMediaCoverPath(path)
	}
	if path == "" {
		return ""
	}
	return "api/mediacover/" + url.PathEscape(app) + "/" + url.PathEscape(instanceID) + "/" + path
}

func extractMediaCoverPath(path string) string {
	lower := strings.ToLower(path)
	idx := strings.Index(lower, "mediacover/")
	if idx >= 0 {
		return path[idx:]
	}
	// /MediaCover/123/file.jpg -> mediacover/123/file.jpg
	if strings.HasPrefix(lower, "mediacover/") {
		return path
	}
	return path
}