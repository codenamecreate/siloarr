package arr

import "strings"

type imageResource struct {
	CoverType string `json:"coverType"`
	URL       string `json:"url"`
	RemoteURL string `json:"remoteUrl"`
}

func pickPoster(images []imageResource) string {
	for _, cover := range []string{"poster", "banner"} {
		if url := firstImageURL(images, cover); url != "" {
			return url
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