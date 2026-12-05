package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/cache"
	"github.com/codenamecreate/siloarr/internal/config"
	"github.com/codenamecreate/siloarr/internal/host"
)

// Day groups items on one calendar date (YYYY-MM-DD).
type Day struct {
	Date  string     `json:"date"`
	Items []arr.Item `json:"items"`
}

// Result is the merged calendar across all enabled sources.
type Result struct {
	Events []Day             `json:"events"`
	Errors []arr.SourceError `json:"errors,omitempty"`
}

// Service aggregates *arr calendars.
type Service struct {
	Store  *config.Store
	Client *arr.Client
	Cache  *cache.Store
}

// Fetch loads and merges items between start and end inclusive (by air date).
func (s *Service) Fetch(ctx context.Context, start, end time.Time) Result {
	settings := s.Store.Get()
	cacheKey := fmt.Sprintf("cal:%s:%s", start.Format("2006-01-02"), end.Format("2006-01-02"))
	if s.Cache != nil {
		if data, ok := s.Cache.Get(cacheKey); ok {
			var res Result
			if jsonUnmarshal(data, &res) == nil {
				return res
			}
		}
	}

	sources := arr.Registry(settings, s.Client)

	var (
		mu     sync.Mutex
		items  []arr.Item
		errors []arr.SourceError
		wg     sync.WaitGroup
	)

	for _, source := range sources {
		wg.Add(1)
		go func(src arr.Source) {
			defer wg.Done()
			rows, err := src.FetchCalendar(ctx, start, end, settings.Options.IncludeUnmonitored)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errors = append(errors, arr.SourceError{
					Source:  src.Name(),
					Message: err.Error(),
				})
				return
			}
			items = append(items, rows...)
		}(source)
	}
	wg.Wait()

	items, _ = host.EnrichPresence(ctx, items)
	s.applyQueueProgress(ctx, settings, &items)

	sort.Slice(items, func(i, j int) bool {
		if items[i].AirAt.Equal(items[j].AirAt) {
			return items[i].Title < items[j].Title
		}
		return items[i].AirAt.Before(items[j].AirAt)
	})

	res := Result{
		Events: groupByDate(items, start, end),
		Errors: errors,
	}
	if s.Cache != nil {
		_ = s.Cache.PutJSON(cacheKey, res)
	}
	return res
}

func (s *Service) applyQueueProgress(ctx context.Context, settings config.Settings, items *[]arr.Item) {
	queueIndex := map[string]arr.QueueRecord{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, src := range arr.ExtendedRegistry(settings, s.Client) {
		wg.Add(1)
		go func(ext arr.ExtendedSource) {
			defer wg.Done()
			recs, err := ext.FetchQueue(ctx)
			if err != nil {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			for _, rec := range recs {
				key := queueKey(rec)
				if key == "" {
					continue
				}
				queueIndex[key] = rec
			}
		}(src)
	}
	wg.Wait()

	for i := range *items {
		key := itemQueueKey((*items)[i])
		if key == "" {
			continue
		}
		if rec, ok := queueIndex[key]; ok && rec.IsDownloading() {
			(*items)[i].Downloading = true
			(*items)[i].DownloadPct = rec.ProgressPercent()
			(*items)[i].Status = arr.StatusDownloading
		}
	}
}

func queueKey(rec arr.QueueRecord) string {
	switch {
	case rec.EpisodeID > 0:
		return fmt.Sprintf("sonarr:%s:ep:%d", rec.InstanceID, rec.EpisodeID)
	case rec.MovieID > 0:
		return fmt.Sprintf("radarr:%s:mv:%d", rec.InstanceID, rec.MovieID)
	default:
		return ""
	}
}

func itemQueueKey(it arr.Item) string {
	switch it.Kind {
	case "episode":
		if it.EpisodeID > 0 {
			return fmt.Sprintf("sonarr:%s:ep:%d", it.InstanceID, it.EpisodeID)
		}
	case "movie":
		if it.MovieID > 0 {
			return fmt.Sprintf("radarr:%s:mv:%d", it.InstanceID, it.MovieID)
		}
	}
	return ""
}

func groupByDate(items []arr.Item, start, end time.Time) []Day {
	startDate := start.Format("2006-01-02")
	endDate := end.Format("2006-01-02")
	byDate := map[string][]arr.Item{}

	for _, item := range items {
		if item.AirDate < startDate || item.AirDate > endDate {
			continue
		}
		byDate[item.AirDate] = append(byDate[item.AirDate], item)
	}

	dates := make([]string, 0, len(byDate))
	for d := range byDate {
		dates = append(dates, d)
	}
	sort.Strings(dates)

	days := make([]Day, 0, len(dates))
	for _, d := range dates {
		dayItems := byDate[d]
		sort.Slice(dayItems, func(i, j int) bool {
			return dayItems[i].Title < dayItems[j].Title
		})
		days = append(days, Day{Date: d, Items: dayItems})
	}
	return days
}

// WindowFromSettings returns [start, end] for the configured horizon (UTC dates).
// The last day is inclusive through 23:59:59 UTC.
func WindowFromSettings(settings config.Settings, now time.Time) (time.Time, time.Time) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	days := settings.Options.HorizonDays
	if days <= 0 {
		days = config.DefaultSettings().Options.HorizonDays
	}
	lastDay := start.AddDate(0, 0, days-1)
	end := time.Date(lastDay.Year(), lastDay.Month(), lastDay.Day(), 23, 59, 59, 0, time.UTC)
	return start, end
}

// ParseDateRange parses optional YYYY-MM-DD query bounds; empty strings use defaults.
func ParseDateRange(startStr, endStr string, settings config.Settings) (time.Time, time.Time, error) {
	defaultStart, defaultEnd := WindowFromSettings(settings, time.Now().UTC())
	start := defaultStart
	end := defaultEnd

	if startStr != "" {
		parsed, err := time.Parse("2006-01-02", startStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("start must be YYYY-MM-DD")
		}
		start = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC)
	}
	if endStr != "" {
		parsed, err := time.Parse("2006-01-02", endStr)
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("end must be YYYY-MM-DD")
		}
		end = time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, time.UTC)
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("end must not be before start")
	}
	maxSpan := 90 * 24 * time.Hour
	if end.Sub(start) > maxSpan {
		return time.Time{}, time.Time{}, fmt.Errorf("date range cannot exceed 90 days")
	}
	return start, end, nil
}

func jsonUnmarshal(data []byte, dest any) error {
	return json.Unmarshal(data, dest)
}