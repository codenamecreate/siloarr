package host

import (
	"context"
	"fmt"
	"strconv"

	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/codenamecreate/siloarr/internal/arr"
)

const maxPresenceBatch = 100

// EnrichPresence marks calendar items with Silo library presence when RuntimeHost is available.
func EnrichPresence(ctx context.Context, items []arr.Item) ([]arr.Item, error) {
	host := sdkruntime.Host()
	if host == nil {
		return items, nil
	}
	info, err := host.GetHostInfo(ctx)
	if err != nil {
		return items, nil
	}
	base := stringsTrimRight(info.PublicBaseURL, "/")

	movies := make([]string, 0, len(items))
	tv := make([]string, 0, len(items))
	movieIdx := map[string][]int{}
	tvIdx := map[string][]int{}

	for i, it := range items {
		if it.TmdbID <= 0 {
			continue
		}
		id := strconv.Itoa(it.TmdbID)
		switch it.Kind {
		case "movie":
			movies = append(movies, id)
			movieIdx[id] = append(movieIdx[id], i)
		case "episode":
			tv = append(tv, id)
			tvIdx[id] = append(tvIdx[id], i)
		}
	}

	applyPresence := func(ids []string, mediaType string, index map[string][]int) {
		for start := 0; start < len(ids); start += maxPresenceBatch {
			end := start + maxPresenceBatch
			if end > len(ids) {
				end = len(ids)
			}
			batch := ids[start:end]
			if len(batch) == 0 {
				continue
			}
			resp, err := host.CheckMediaPresence(ctx, "tmdb", mediaType, batch)
			if err != nil {
				continue
			}
			for id, presence := range resp {
				for _, idx := range index[id] {
					items[idx].InLibrary = true
					if presence.MediaID != "" && base != "" {
						items[idx].SiloURL = fmt.Sprintf("%s/detail/%s", base, presence.MediaID)
					}
				}
			}
		}
	}

	applyPresence(uniqueStrings(movies), "movie", movieIdx)
	applyPresence(uniqueStrings(tv), "tv", tvIdx)
	return items, nil
}

func uniqueStrings(in []string) []string {
	seen := map[string]struct{}{}
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func stringsTrimRight(s, cut string) string {
	for len(s) > 0 && len(cut) > 0 && s[len(s)-len(cut):] == cut {
		s = s[:len(s)-len(cut)]
	}
	return s
}