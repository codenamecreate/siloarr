package httpapi

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/codenamecreate/siloarr/internal/arr"
)

type queueResult struct {
	Records []arr.QueueRecord `json:"records"`
	Errors  []arr.SourceError `json:"errors,omitempty"`
}

type wantedResult struct {
	Items  []arr.WantedItem  `json:"items"`
	Errors []arr.SourceError `json:"errors,omitempty"`
}

type healthResult struct {
	Reports []arr.HealthReport `json:"reports"`
}

func (s *Server) fetchQueue(ctx context.Context) queueResult {
	cacheKey := "queue:all"
	if s.Cache != nil {
		if data, ok := s.Cache.Get(cacheKey); ok {
			var res queueResult
			if json.Unmarshal(data, &res) == nil {
				return res
			}
		}
	}
	var (
		mu      sync.Mutex
		records []arr.QueueRecord
		errors  []arr.SourceError
		wg      sync.WaitGroup
	)
	for _, src := range arr.ExtendedRegistry(s.Store.Get(), s.Client) {
		wg.Add(1)
		go func(ext arr.ExtendedSource) {
			defer wg.Done()
			recs, err := ext.FetchQueue(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errors = append(errors, arr.SourceError{Source: ext.Name(), Message: err.Error()})
				return
			}
			records = append(records, recs...)
		}(src)
	}
	wg.Wait()
	res := queueResult{Records: records, Errors: errors}
	if s.Cache != nil {
		_ = s.Cache.PutJSON(cacheKey, res)
	}
	return res
}

func (s *Server) fetchWanted(ctx context.Context) wantedResult {
	cacheKey := "wanted:all"
	if s.Cache != nil {
		if data, ok := s.Cache.Get(cacheKey); ok {
			var res wantedResult
			if json.Unmarshal(data, &res) == nil {
				return res
			}
		}
	}
	var (
		mu     sync.Mutex
		items  []arr.WantedItem
		errors []arr.SourceError
		wg     sync.WaitGroup
	)
	for _, src := range arr.ExtendedRegistry(s.Store.Get(), s.Client) {
		wg.Add(1)
		go func(ext arr.ExtendedSource) {
			defer wg.Done()
			rows, err := ext.FetchWanted(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errors = append(errors, arr.SourceError{Source: ext.Name(), Message: err.Error()})
				return
			}
			items = append(items, rows...)
		}(src)
	}
	wg.Wait()
	res := wantedResult{Items: items, Errors: errors}
	if s.Cache != nil {
		_ = s.Cache.PutJSON(cacheKey, res)
	}
	return res
}

func (s *Server) fetchHealth(ctx context.Context) healthResult {
	cacheKey := "health:all"
	if s.Cache != nil {
		if data, ok := s.Cache.Get(cacheKey); ok {
			var res healthResult
			if json.Unmarshal(data, &res) == nil {
				return res
			}
		}
	}
	settings := s.Store.Get()
	var (
		mu      sync.Mutex
		reports []arr.HealthReport
		wg      sync.WaitGroup
	)
	for _, src := range arr.ExtendedRegistry(settings, s.Client) {
		wg.Add(1)
		go func(ext arr.ExtendedSource) {
			defer wg.Done()
			rep, err := ext.FetchHealth(ctx)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && rep.Error == "" {
				rep.Error = err.Error()
			}
			reports = append(reports, rep)
		}(src)
	}
	wg.Wait()
	if settings.Prowlarr.Enabled {
		p := arr.NewProwlarr(s.Client, settings.Prowlarr)
		if rep, err := p.FetchHealth(ctx); err != nil || rep.Error != "" || len(rep.Issues) > 0 {
			if err != nil && rep.Error == "" {
				rep.Error = err.Error()
			}
			reports = append(reports, rep)
		}
	}
	res := healthResult{Reports: reports}
	if s.Cache != nil {
		_ = s.Cache.PutJSON(cacheKey, res)
	}
	return res
}