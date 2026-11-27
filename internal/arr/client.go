package arr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBytes = 8 << 20

// Client performs credentialed JSON requests to *arr APIs.
type Client struct {
	HTTP *http.Client
}

// NewClient returns a client with a bounded timeout.
func NewClient() *Client {
	return &Client{
		HTTP: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetCalendar calls GET /api/v3/calendar for Sonarr or Radarr.
func (c *Client) GetCalendar(ctx context.Context, baseURL, apiKey string, start, end time.Time, includeUnmonitored bool, includeSeries bool) ([]byte, error) {
	endpoint, err := url.Parse(strings.TrimRight(baseURL, "/") + "/api/v3/calendar")
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	q := endpoint.Query()
	q.Set("start", start.UTC().Format(time.RFC3339))
	q.Set("end", end.UTC().Format(time.RFC3339))
	q.Set("unmonitored", fmt.Sprintf("%t", includeUnmonitored))
	if includeSeries {
		q.Set("includeSeries", "true")
	}
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Api-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// Ping calls GET /api/v3/system/status.
func (c *Client) Ping(ctx context.Context, baseURL, apiKey string) error {
	endpoint := strings.TrimRight(baseURL, "/") + "/api/v3/system/status"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-Api-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// DecodeJSON unmarshals a JSON array into dest.
func DecodeJSON(data []byte, dest any) error {
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	return nil
}