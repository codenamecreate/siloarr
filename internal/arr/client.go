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

// GetPath performs GET with API key and returns body + status code.
func (c *Client) GetPath(ctx context.Context, baseURL, apiKey, path string) ([]byte, int, error) {
	endpoint := strings.TrimRight(baseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("X-Api-Key", apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

// GetJSON performs GET and unmarshals JSON on 2xx.
func (c *Client) GetJSON(ctx context.Context, baseURL, apiKey, path string, dest any) error {
	body, code, err := c.GetPath(ctx, baseURL, apiKey, path)
	if err != nil {
		return err
	}
	if code < 200 || code >= 300 {
		return fmt.Errorf("HTTP %d: %s", code, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, dest); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	return nil
}

// GetMediaCover proxies GET /api/v3/mediacover/...
func (c *Client) GetMediaCover(ctx context.Context, baseURL, apiKey, coverPath string) ([]byte, string, int, error) {
	path := strings.TrimPrefix(coverPath, "/")
	if !strings.HasPrefix(path, "api/") {
		path = "api/v3/mediacover/" + path
	}
	endpoint := strings.TrimRight(baseURL, "/") + "/" + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", 0, err
	}
	req.Header.Set("X-Api-Key", apiKey)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, "", 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, "", resp.StatusCode, err
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	return body, ct, resp.StatusCode, nil
}

// GetCalendar calls the Sonarr or Radarr calendar endpoint.
func (c *Client) GetCalendar(ctx context.Context, baseURL, apiKey string, apiPrefix string, start, end time.Time, includeUnmonitored, includeSeries bool, sonarrV5 bool) ([]byte, error) {
	endpoint, err := url.Parse(strings.TrimRight(baseURL, "/") + apiPrefix + "/calendar")
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	q := endpoint.Query()
	q.Set("start", start.UTC().Format(time.RFC3339))
	q.Set("end", end.UTC().Format(time.RFC3339))
	if sonarrV5 {
		q.Set("includeUnmonitored", fmt.Sprintf("%t", includeUnmonitored))
		if includeSeries {
			// v5: includeSubresources is an array of CalendarSubresource enum values, not a boolean.
			q.Add("includeSubresources", "series")
			q.Add("includeSubresources", "images")
		}
	} else {
		q.Set("unmonitored", fmt.Sprintf("%t", includeUnmonitored))
		if includeSeries {
			q.Set("includeSeries", "true")
		}
	}
	fullPath := apiPrefix + "/calendar?" + q.Encode()
	body, code, err := c.GetPath(ctx, baseURL, apiKey, fullPath)
	if err != nil {
		return nil, err
	}
	if code < 200 || code >= 300 {
		return nil, fmt.Errorf("HTTP %d: %s", code, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// QueuePage fetches queue records.
func (c *Client) GetQueue(ctx context.Context, baseURL, apiKey, apiPrefix string) ([]QueueRecord, error) {
	var out queueResponse
	path := apiPrefix + "/queue?page=1&pageSize=100&includeUnknownSeriesItems=true&includeMovie=true"
	if err := c.GetJSON(ctx, baseURL, apiKey, path, &out); err != nil {
		return nil, err
	}
	return out.Records, nil
}

// QueueStatus fetches queue status summary.
func (c *Client) GetQueueStatus(ctx context.Context, baseURL, apiKey, apiPrefix string) (QueueStatus, error) {
	var st QueueStatus
	if err := c.GetJSON(ctx, baseURL, apiKey, apiPrefix+"/queue/status", &st); err != nil {
		return QueueStatus{}, err
	}
	return st, nil
}

// GetWantedMissing fetches monitored missing items.
func (c *Client) GetWantedMissing(ctx context.Context, baseURL, apiKey, apiPrefix string, page int) (WantedPage, error) {
	if page <= 0 {
		page = 1
	}
	var out WantedPage
	path := fmt.Sprintf("%s/wanted/missing?page=%d&pageSize=100&monitored=true", apiPrefix, page)
	if err := c.GetJSON(ctx, baseURL, apiKey, path, &out); err != nil {
		return WantedPage{}, err
	}
	return out, nil
}

// GetHealth fetches health checks.
func (c *Client) GetHealth(ctx context.Context, baseURL, apiKey, apiPrefix string) ([]HealthIssue, error) {
	var issues []HealthIssue
	if err := c.GetJSON(ctx, baseURL, apiKey, apiPrefix+"/health", &issues); err != nil {
		return nil, err
	}
	return issues, nil
}

// DecodeJSON unmarshals a JSON array into dest.
func DecodeJSON(data []byte, dest any) error {
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("parse response: %w", err)
	}
	return nil
}