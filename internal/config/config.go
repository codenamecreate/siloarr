package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

const (
	KeySonarr           = "sonarr"
	KeyRadarr           = "radarr"
	KeySonarrInstances  = "sonarr_instances"
	KeyRadarrInstances  = "radarr_instances"
	KeySonarrExtra      = "sonarr_extra"
	KeyRadarrExtra      = "radarr_extra"
	KeyProwlarr         = "prowlarr"
	KeyOptions          = "options"
	KeyWebhook          = "webhook"
)

// Instance holds connection settings for one *arr application.
type Instance struct {
	ID          string `json:"id,omitempty"`
	Enabled     bool   `json:"enabled"`
	DisplayName string `json:"display_name"`
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
}

// ProwlarrConfig holds Prowlarr connection settings.
type ProwlarrConfig struct {
	Enabled     bool   `json:"enabled"`
	DisplayName string `json:"display_name"`
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
}

// Options tune calendar fetching.
type Options struct {
	HorizonDays        int  `json:"horizon_days"`
	IncludeUnmonitored bool `json:"include_unmonitored"`
	CacheTTLSeconds    int  `json:"cache_ttl_seconds"`
}

// WebhookOptions configure optional Connect webhooks for cache invalidation.
type WebhookOptions struct {
	Enabled bool   `json:"enabled"`
	Secret  string `json:"secret"`
}

// Settings is the plugin’s effective global configuration.
type Settings struct {
	SonarrInstances []Instance     `json:"sonarr_instances"`
	RadarrInstances []Instance     `json:"radarr_instances"`
	Prowlarr        ProwlarrConfig `json:"prowlarr"`
	Options         Options        `json:"options"`
	Webhook         WebhookOptions `json:"webhook"`

	// Legacy single-instance keys (migrated on read).
	Sonarr Instance `json:"sonarr"`
	Radarr Instance `json:"radarr"`
}

// DefaultSettings returns defaults used before an operator saves settings.
func DefaultSettings() Settings {
	return Settings{
		SonarrInstances: []Instance{{DisplayName: "Sonarr"}},
		RadarrInstances: []Instance{{DisplayName: "Radarr"}},
		Prowlarr:        ProwlarrConfig{DisplayName: "Prowlarr"},
		Options: Options{
			HorizonDays:     14,
			CacheTTLSeconds: 120,
		},
	}
}

// SonarrSources returns enabled Sonarr instances with normalized display names.
func (s Settings) SonarrSources() []Instance {
	return normalizeInstances(s.SonarrInstances, "Sonarr")
}

// RadarrSources returns enabled Radarr instances with normalized display names.
func (s Settings) RadarrSources() []Instance {
	return normalizeInstances(s.RadarrInstances, "Radarr")
}

func normalizeInstances(insts []Instance, defaultLabel string) []Instance {
	var out []Instance
	for i, inst := range insts {
		if !inst.Enabled || inst.BaseURL == "" || inst.APIKey == "" {
			continue
		}
		if inst.DisplayName == "" {
			if len(insts) > 1 {
				inst.DisplayName = fmt.Sprintf("%s %d", defaultLabel, i+1)
			} else {
				inst.DisplayName = defaultLabel
			}
		}
		if inst.ID == "" {
			inst.ID = fmt.Sprintf("%s-%d", defaultLabel, i)
		}
		out = append(out, inst)
	}
	return out
}

// Store holds the current settings updated by Runtime.Configure.
type Store struct {
	mu       sync.RWMutex
	settings Settings
}

// NewStore creates a store with defaults.
func NewStore() *Store {
	return &Store{settings: DefaultSettings()}
}

// Get returns a snapshot of the current settings.
func (s *Store) Get() Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.settings
}

// Apply replaces settings from host configuration entries.
func (s *Store) Apply(entries []*pluginv1.ConfigEntry) error {
	next := DefaultSettings()
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		raw := entry.GetValue().AsMap()
		if raw == nil {
			raw = map[string]any{}
		}
		switch entry.GetKey() {
		case KeySonarr:
			if err := decodeMap(raw, &next.Sonarr); err != nil {
				return fmt.Errorf("sonarr settings: %w", err)
			}
		case KeyRadarr:
			if err := decodeMap(raw, &next.Radarr); err != nil {
				return fmt.Errorf("radarr settings: %w", err)
			}
		case KeySonarrInstances:
			if err := decodeMap(raw, &next.SonarrInstances); err != nil {
				return fmt.Errorf("sonarr_instances: %w", err)
			}
		case KeyRadarrInstances:
			if err := decodeMap(raw, &next.RadarrInstances); err != nil {
				return fmt.Errorf("radarr_instances: %w", err)
			}
		case KeySonarrExtra:
			var extra []Instance
			if err := decodeExtraInstances(raw, &extra); err != nil {
				return fmt.Errorf("sonarr_extra: %w", err)
			}
			next.SonarrInstances = append(next.SonarrInstances, extra...)
		case KeyRadarrExtra:
			var extra []Instance
			if err := decodeExtraInstances(raw, &extra); err != nil {
				return fmt.Errorf("radarr_extra: %w", err)
			}
			next.RadarrInstances = append(next.RadarrInstances, extra...)
		case KeyProwlarr:
			if err := decodeMap(raw, &next.Prowlarr); err != nil {
				return fmt.Errorf("prowlarr settings: %w", err)
			}
		case KeyOptions:
			if err := decodeMap(raw, &next.Options); err != nil {
				return fmt.Errorf("calendar options: %w", err)
			}
		case KeyWebhook:
			if err := decodeMap(raw, &next.Webhook); err != nil {
				return fmt.Errorf("webhook settings: %w", err)
			}
		}
	}
	migrateLegacyInstances(&next)
	if next.Options.HorizonDays <= 0 {
		next.Options.HorizonDays = DefaultSettings().Options.HorizonDays
	}
	if next.Options.HorizonDays > 90 {
		next.Options.HorizonDays = 90
	}
	if next.Options.CacheTTLSeconds <= 0 {
		next.Options.CacheTTLSeconds = DefaultSettings().Options.CacheTTLSeconds
	}
	if next.Prowlarr.DisplayName == "" {
		next.Prowlarr.DisplayName = "Prowlarr"
	}
	s.mu.Lock()
	s.settings = next
	s.mu.Unlock()
	return nil
}

func migrateLegacyInstances(next *Settings) {
	if len(next.SonarrInstances) == 0 {
		if next.Sonarr.Enabled || next.Sonarr.BaseURL != "" {
			next.SonarrInstances = []Instance{next.Sonarr}
		}
	} else if next.Sonarr.Enabled && next.Sonarr.BaseURL != "" {
		// Legacy sonarr block overrides first instance when instances array exists.
		inst := next.Sonarr
		if len(next.SonarrInstances) > 0 {
			next.SonarrInstances[0] = inst
		} else {
			next.SonarrInstances = []Instance{inst}
		}
	}
	if len(next.RadarrInstances) == 0 {
		if next.Radarr.Enabled || next.Radarr.BaseURL != "" {
			next.RadarrInstances = []Instance{next.Radarr}
		}
	} else if next.Radarr.Enabled && next.Radarr.BaseURL != "" {
		inst := next.Radarr
		if len(next.RadarrInstances) > 0 {
			next.RadarrInstances[0] = inst
		} else {
			next.RadarrInstances = []Instance{inst}
		}
	}
}

func decodeExtraInstances(raw map[string]any, dest *[]Instance) error {
	// Admin may store {"instances":[...]} or a bare array via json field.
	if v, ok := raw["instances"]; ok {
		if s, ok := v.(string); ok {
			s = strings.TrimSpace(s)
			if s == "" || s == "[]" {
				return nil
			}
			return json.Unmarshal([]byte(s), dest)
		}
		data, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return json.Unmarshal(data, dest)
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	// Try array first.
	if err := json.Unmarshal(data, dest); err == nil && len(*dest) > 0 {
		return nil
	}
	var single Instance
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	*dest = append(*dest, single)
	return nil
}

// ParseSettings builds settings from configuration entries without mutating a store.
func ParseSettings(entries []*pluginv1.ConfigEntry) (Settings, error) {
	tmp := NewStore()
	if err := tmp.Apply(entries); err != nil {
		return Settings{}, err
	}
	return tmp.Get(), nil
}

func decodeMap(raw map[string]any, dest any) error {
	data, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}