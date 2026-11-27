package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/codenamefez/siloarr/internal/calendar"
	"github.com/codenamefez/siloarr/internal/config"
)

// Server implements http_routes.v1 for the calendar page and API.
type Server struct {
	Calendar *calendar.Service
	Store    *config.Store
}

func (s *Server) Handle(ctx context.Context, req *pluginv1.HandleHTTPRequest) (*pluginv1.HandleHTTPResponse, error) {
	path := req.GetPath()
	if path == "" {
		path = "/"
	}

	switch {
	case path == "/api/calendar" || strings.HasPrefix(path, "/api/calendar/"):
		if req.GetMethod() != http.MethodGet {
			return textResponse(http.StatusMethodNotAllowed, "method not allowed"), nil
		}
		return s.handleCalendarAPI(ctx, req)
	default:
		if req.GetMethod() != http.MethodGet {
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