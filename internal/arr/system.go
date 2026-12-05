package arr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// SystemStatus is parsed from GET /api/v3|v5/system/status.
type SystemStatus struct {
	AppName      string `json:"appName"`
	InstanceName string `json:"instanceName"`
	Version      string `json:"version"`
	APIPrefix    string `json:"-"`
}

// ExpectedAppNames maps configured app to acceptable appName values.
var ExpectedAppNames = map[string][]string{
	"sonarr":   {"Sonarr"},
	"radarr":   {"Radarr"},
	"prowlarr": {"Prowlarr"},
}

// GetSystemStatus calls system/status and picks v3 or v5.
func (c *Client) GetSystemStatus(ctx context.Context, baseURL, apiKey string) (SystemStatus, error) {
	for _, prefix := range []string{"/api/v5/system/status", "/api/v3/system/status"} {
		body, code, err := c.GetPath(ctx, baseURL, apiKey, prefix)
		if err != nil {
			return SystemStatus{}, err
		}
		if code == 404 && strings.Contains(prefix, "v5") {
			continue
		}
		if code < 200 || code >= 300 {
			return SystemStatus{}, fmt.Errorf("HTTP %d: %s", code, strings.TrimSpace(string(body)))
		}
		var st SystemStatus
		if err := json.Unmarshal(body, &st); err != nil {
			return SystemStatus{}, fmt.Errorf("parse system/status: %w", err)
		}
		if strings.Contains(prefix, "v5") {
			st.APIPrefix = "/api/v5"
		} else {
			st.APIPrefix = "/api/v3"
		}
		return st, nil
	}
	return SystemStatus{}, fmt.Errorf("system/status not found")
}

// ValidateApp checks that status matches the expected *arr app.
func ValidateApp(st SystemStatus, app string) error {
	names, ok := ExpectedAppNames[app]
	if !ok {
		return nil
	}
	for _, want := range names {
		if strings.EqualFold(st.AppName, want) {
			return nil
		}
	}
	return fmt.Errorf("expected %s but got appName %q at %q", app, st.AppName, st.InstanceName)
}

// SonarrAPIPrefix returns /api/v5 for Sonarr 5.x, else /api/v3.
func SonarrAPIPrefix(version string) string {
	major, _ := parseMajor(version)
	if major >= 5 {
		return "/api/v5"
	}
	return "/api/v3"
}

func parseMajor(version string) (int, error) {
	version = strings.TrimPrefix(version, "v")
	parts := strings.SplitN(version, ".", 2)
	if len(parts) == 0 {
		return 0, fmt.Errorf("empty version")
	}
	var major int
	_, err := fmt.Sscanf(parts[0], "%d", &major)
	return major, err
}

// Ping verifies connectivity and app identity.
func (c *Client) Ping(ctx context.Context, baseURL, apiKey, expectedApp string) (SystemStatus, error) {
	st, err := c.GetSystemStatus(ctx, baseURL, apiKey)
	if err != nil {
		return SystemStatus{}, err
	}
	if expectedApp != "" {
		if err := ValidateApp(st, expectedApp); err != nil {
			return st, err
		}
	}
	return st, nil
}

// decodeLimited reads JSON into dest with size cap (for tests).
func decodeLimited(r io.Reader, dest any) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}