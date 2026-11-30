package digest

import (
	"context"
	"encoding/json"
	"time"

	sdkruntime "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/cache"
	"github.com/codenamecreate/siloarr/internal/calendar"
	"github.com/codenamecreate/siloarr/internal/config"
)

const stateKey = "digest_v1"

// Snapshot is cached digest data for the plugin page.
type Snapshot struct {
	GeneratedAt time.Time    `json:"generated_at"`
	Today       []arr.Item   `json:"today"`
	ThisWeek    []arr.Item   `json:"this_week"`
	Errors      []arr.SourceError `json:"errors,omitempty"`
}

// Service builds and caches digest snapshots.
type Service struct {
	Calendar *calendar.Service
	Store    *config.Store
	Cache    *cache.Store
}

// Refresh rebuilds digest data and optionally persists to instance state.
func (s *Service) Refresh(ctx context.Context) (Snapshot, error) {
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 6)
	end = time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, time.UTC)

	res := s.Calendar.Fetch(ctx, start, end)
	snap := Snapshot{
		GeneratedAt: now,
		Errors:      res.Errors,
	}
	todayStr := start.Format("2006-01-02")
	for _, day := range res.Events {
		if day.Date == todayStr {
			snap.Today = append(snap.Today, day.Items...)
		}
		snap.ThisWeek = append(snap.ThisWeek, day.Items...)
	}

	if s.Cache != nil {
		_ = s.Cache.PutJSON(stateKey, snap)
	}
	host := sdkruntime.Host()
	if host != nil {
		data, _ := json.Marshal(snap)
		_ = host.WriteInstanceState(ctx, stateKey, data)
	}
	return snap, nil
}

// Load returns cached digest or rebuilds on miss.
func (s *Service) Load(ctx context.Context) (Snapshot, error) {
	if s.Cache != nil {
		if data, ok := s.Cache.Get(stateKey); ok {
			var snap Snapshot
			if json.Unmarshal(data, &snap) == nil {
				return snap, nil
			}
		}
	}
	host := sdkruntime.Host()
	if host != nil {
		data, found, err := host.ReadInstanceState(ctx, stateKey)
		if err == nil && found && len(data) > 0 {
			var snap Snapshot
			if json.Unmarshal(data, &snap) == nil {
				return snap, nil
			}
		}
	}
	return s.Refresh(ctx)
}