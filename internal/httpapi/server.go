package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/cache"
	"github.com/codenamecreate/siloarr/internal/calendar"
	"github.com/codenamecreate/siloarr/internal/config"
	"github.com/codenamecreate/siloarr/internal/digest"
)

// Server implements http_routes.v1 for the calendar page and API.
type Server struct {
	Calendar *calendar.Service
	Digest   *digest.Service
	Store    *config.Store
	Client   *arr.Client
	Cache    *cache.Store
}

func (s *Server) Handle(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	path := req.GetPath()
	if path == "" {
		path = "/"
	}
	method := req.GetMethod()

	switch {
	case path == "/api/calendar" || strings.HasPrefix(path, "/api/calendar/"):
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return s.handleCalendarAPI(ctx, req)
	case path == "/api/queue":
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return jsonResponse(http.StatusOK, s.fetchQueue(ctx))
	case path == "/api/wanted":
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return jsonResponse(http.StatusOK, s.fetchWanted(ctx))
	case path == "/api/health":
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return jsonResponse(http.StatusOK, s.fetchHealth(ctx))
	case path == "/api/prowlarr":
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return s.handleProwlarr(ctx)
	case path == "/api/digest":
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return s.handleDigest(ctx)
	case strings.HasPrefix(path, "/api/mediacover/"):
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return s.handleMediaCover(ctx, path)
	case path == "/api/webhook/refresh":
		return s.handleWebhook(ctx, req)
	default:
		if method != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return htmlResponse(http.StatusOK, calendarPageHTML()), nil
	}
}

func (s *Server) handleCalendarAPI(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	q := map[string]any{}
	if req.GetQuery() != nil {
		q = req.GetQuery().AsMap()
	}
	startStr := stringValue(q, "start")
	endStr := stringValue(q, "end")

	settings := s.Store.Get()
	start, end, err := calendar.ParseDateRange(startStr, endStr, settings)
	if err != nil {
		return jsonResponse(http.StatusBadRequest, map[string]any{
			"error": err.Error(),
		})
	}

	result := s.Calendar.Fetch(ctx, start, end)
	body, err := json.Marshal(result)
	if err != nil {
		return textResponse(http.StatusInternalServerError, "failed to encode response"), nil
	}
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(http.StatusOK),
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}, nil
}

func (s *Server) handleProwlarr(ctx context.Context) (*pluginv1.HandleHTTPResponse, error) {
	settings := s.Store.Get()
	p := arr.NewProwlarr(s.Client, settings.Prowlarr)
	dash, err := p.FetchDashboard(ctx)
	if err != nil && dash.Error == "" {
		dash.Error = err.Error()
	}
	return jsonResponse(http.StatusOK, dash)
}

func (s *Server) handleDigest(ctx context.Context) (*pluginv1.HandleHTTPResponse, error) {
	if s.Digest == nil {
		return jsonResponse(http.StatusServiceUnavailable, map[string]string{"error": "digest not configured"})
	}
	snap, err := s.Digest.Load(ctx)
	if err != nil {
		return jsonResponse(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return jsonResponse(http.StatusOK, snap)
}

func (s *Server) handleMediaCover(ctx context.Context, path string) (*pluginv1.HandleHTTPResponse, error) {
	// /api/mediacover/{app}/{instanceID}/{rest...}
	trim := strings.TrimPrefix(path, "/api/mediacover/")
	parts := strings.SplitN(trim, "/", 3)
	if len(parts) < 3 {
		return textResponse(http.StatusBadRequest, "invalid mediacover path"), nil
	}
	app, instID, coverPath := parts[0], parts[1], parts[2]
	inst, ok := s.lookupInstance(app, instID)
	if !ok {
		return textResponse(http.StatusNotFound, "unknown instance"), nil
	}
	if !strings.HasPrefix(coverPath, "mediacover/") {
		coverPath = "mediacover/" + coverPath
	}
	body, ct, code, err := s.Client.GetMediaCover(ctx, inst.BaseURL, inst.APIKey, coverPath)
	if err != nil {
		return textResponse(http.StatusBadGateway, err.Error()), nil
	}
	if code < 200 || code >= 300 {
		return textResponse(code, "upstream error"), nil
	}
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(http.StatusOK),
		Headers:    map[string]string{"Content-Type": ct, "Cache-Control": "private, max-age=3600"},
		Body:       body,
	}, nil
}

func (s *Server) lookupInstance(app, id string) (config.Instance, bool) {
	settings := s.Store.Get()
	switch app {
	case "sonarr":
		for _, inst := range settings.SonarrSources() {
			if inst.ID == id {
				return inst, true
			}
		}
	case "radarr":
		for _, inst := range settings.RadarrSources() {
			if inst.ID == id {
				return inst, true
			}
		}
	}
	return config.Instance{}, false
}

func (s *Server) handleWebhook(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	settings := s.Store.Get()
	if !settings.Webhook.Enabled {
		return textResponse(http.StatusNotFound, "not found"), nil
	}
	if req.GetMethod() != http.MethodPost {
		return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
	}
	secret := settings.Webhook.Secret
	if secret != "" {
		hdr := ""
		if req.GetHeaders() != nil {
			hdr = req.GetHeaders()["X-Siloarr-Webhook-Secret"]
			if hdr == "" {
				hdr = req.GetHeaders()["x-siloarr-webhook-secret"]
			}
		}
		if subtle.ConstantTimeCompare([]byte(hdr), []byte(secret)) != 1 {
			return textResponse(http.StatusUnauthorized, "invalid secret"), nil
		}
	}
	if s.Cache != nil {
		s.Cache.Flush()
	}
	if s.Digest != nil {
		_, _ = s.Digest.Refresh(ctx)
	}
	return jsonResponse(http.StatusOK, map[string]string{"status": "refreshed"})
}

func stringValue(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return strings.Trim(string(b), `"`)
	}
}

func textResponse(status int, body string) *pluginv1.HandleHTTPResponse {
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(status),
		Headers:    map[string]string{"Content-Type": "text/plain; charset=utf-8"},
		Body:       []byte(body),
	}
}

func htmlResponse(status int, body string) *pluginv1.HandleHTTPResponse {
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(status),
		Headers:    map[string]string{"Content-Type": "text/html; charset=utf-8"},
		Body:       []byte(body),
	}
}

func jsonResponse(status int, value any) (*pluginv1.HandleHTTPResponse, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return textResponse(http.StatusInternalServerError, "failed to encode response"), nil
	}
	return &pluginv1.HandleHTTPResponse{
		StatusCode: int32(status),
		Headers:    map[string]string{"Content-Type": "application/json"},
		Body:       body,
	}, nil
}