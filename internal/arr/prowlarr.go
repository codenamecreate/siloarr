package arr

import (
	"context"
	"fmt"

	"github.com/codenamecreate/siloarr/internal/config"
)

const prowlarrPrefix = "/api/v1"

// Prowlarr wraps the Prowlarr API (read-only dashboards).
type Prowlarr struct {
	client *Client
	cfg    config.ProwlarrConfig
}

func NewProwlarr(client *Client, cfg config.ProwlarrConfig) *Prowlarr {
	return &Prowlarr{client: client, cfg: cfg}
}

func (p *Prowlarr) Name() string {
	if p.cfg.DisplayName != "" {
		return p.cfg.DisplayName
	}
	return "Prowlarr"
}

func (p *Prowlarr) enabled() bool {
	return p.cfg.Enabled && p.cfg.BaseURL != "" && p.cfg.APIKey != ""
}

// Indexer is a configured indexer (no search).
type Indexer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Protocol     string `json:"protocol"`
	Priority     int    `json:"priority"`
	Enable       bool   `json:"enable"`
	Redirect     bool   `json:"redirect"`
	SupportsRSS  bool   `json:"supportsRss"`
	SupportsSearch bool `json:"supportsSearch"`
	Tags         []int  `json:"tags"`
}

// IndexerStatus row from /indexerstatus.
type IndexerStatus struct {
	IndexerID      int    `json:"indexerId"`
	DisabledTill   string `json:"disabledTill"`
	InitialFailure string `json:"initialFailure"`
	MostRecentFailure string `json:"mostRecentFailure"`
}

// IndexerStats summarizes indexer activity.
type IndexerStats struct {
	NumberOfIndexers int `json:"numberOfIndexers"`
}

// Application is a synced *arr app in Prowlarr.
type Application struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	SyncLevel string `json:"syncLevel"`
}

// ProwlarrDashboard aggregates read-only Prowlarr state.
type ProwlarrDashboard struct {
	Source      string          `json:"source"`
	System      SystemStatus    `json:"system,omitempty"`
	Indexers    []Indexer       `json:"indexers,omitempty"`
	Statuses    []IndexerStatus `json:"indexer_status,omitempty"`
	Stats       IndexerStats    `json:"stats,omitempty"`
	Applications []Application  `json:"applications,omitempty"`
	Health      []HealthIssue   `json:"health,omitempty"`
	Error       string          `json:"error,omitempty"`
}

// FetchDashboard loads indexer list, status, stats, applications, health, and system.
func (p *Prowlarr) FetchDashboard(ctx context.Context) (ProwlarrDashboard, error) {
	out := ProwlarrDashboard{Source: p.Name()}
	if !p.enabled() {
		return out, fmt.Errorf("prowlarr not configured")
	}
	st, err := p.client.Ping(ctx, p.cfg.BaseURL, p.cfg.APIKey, "prowlarr")
	if err != nil {
		out.Error = err.Error()
		return out, err
	}
	out.System = st

	if err := p.client.GetJSON(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix+"/indexer", &out.Indexers); err != nil {
		out.Error = err.Error()
		return out, err
	}
	_ = p.client.GetJSON(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix+"/indexerstatus", &out.Statuses)
	_ = p.client.GetJSON(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix+"/indexerstats", &out.Stats)
	_ = p.client.GetJSON(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix+"/application", &out.Applications)
	issues, err := p.client.GetHealth(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix)
	if err == nil {
		out.Health = issues
	}
	return out, nil
}

// FetchHealth returns Prowlarr health issues.
func (p *Prowlarr) FetchHealth(ctx context.Context) (HealthReport, error) {
	if !p.enabled() {
		return HealthReport{}, fmt.Errorf("prowlarr not configured")
	}
	issues, err := p.client.GetHealth(ctx, p.cfg.BaseURL, p.cfg.APIKey, prowlarrPrefix)
	if err != nil {
		return HealthReport{Source: p.Name(), ArrApp: "prowlarr", Error: err.Error()}, err
	}
	ok := true
	for _, iss := range issues {
		if iss.Type == "error" {
			ok = false
		}
	}
	return HealthReport{Source: p.Name(), ArrApp: "prowlarr", OK: ok && len(issues) == 0, Issues: issues}, nil
}