package config

import (
	"encoding/json"
	"fmt"
	"sync"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

const (
	KeySonarr  = "sonarr"
	KeyRadarr  = "radarr"
	KeyOptions = "options"
)

// Instance holds connection settings for one *arr application.
type Instance struct {
	Enabled     bool   `json:"enabled"`
	DisplayName string `json:"display_name"`
	BaseURL     string `json:"base_url"`
	APIKey      string `json:"api_key"`
}

// Options tune calendar fetching.
type Options struct {
	HorizonDays        int  `json:"horizon_days"`
	IncludeUnmonitored bool `json:"include_unmonitored"`
}

// Settings is the plugin’s effective global configuration.
type Settings struct {
	Sonarr  Instance `json:"sonarr"`
	Radarr  Instance `json:"radarr"`
	Options Options  `json:"options"`
}

// DefaultSettings returns defaults used before an operator saves settings.
func DefaultSettings() Settings {
	return Settings{
		Sonarr: Instance{DisplayName: "Sonarr"},
		Radarr: Instance{DisplayName: "Radarr"},
		Options: Options{
			HorizonDays: 14,
		},
	}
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
		case KeyOptions:
			if err := decodeMap(raw, &next.Options); err != nil {
				return fmt.Errorf("calendar options: %w", err)
			}
		}
	}
	if next.Options.HorizonDays <= 0 {
		next.Options.HorizonDays = DefaultSettings().Options.HorizonDays
	}
	if next.Options.HorizonDays > 90 {
		next.Options.HorizonDays = 90
	}
	if next.Sonarr.DisplayName == "" {
		next.Sonarr.DisplayName = "Sonarr"
	}
	if next.Radarr.DisplayName == "" {
		next.Radarr.DisplayName = "Radarr"
	}

	s.mu.Lock()
	s.settings = next
	s.mu.Unlock()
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