package checks

import (
	"context"
	"fmt"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/codenamecreate/siloarr/internal/arr"
	"github.com/codenamecreate/siloarr/internal/config"
)

// Server implements ConfigurationChecks for the Silo admin UI.
type Server struct {
	Client *arr.Client
}

func (s *Server) TestConfiguration(ctx context.Context, req *pluginv1.TestConfigurationRequest) (*pluginv1.TestConfigurationResponse, error) {
	settings, err := config.ParseSettings(req.GetConfig())
	if err != nil {
		return &pluginv1.TestConfigurationResponse{
			Ok:      false,
			Message: err.Error(),
		}, nil
	}

	var problems []string
	for _, inst := range settings.SonarrSources() {
		if err := validateInstance(ctx, s.Client, inst, "sonarr", "Sonarr"); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", inst.DisplayName, err))
		}
	}
	for _, inst := range settings.RadarrSources() {
		if err := validateInstance(ctx, s.Client, inst, "radarr", "Radarr"); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", inst.DisplayName, err))
		}
	}
	if settings.Prowlarr.Enabled && strings.TrimSpace(settings.Prowlarr.BaseURL) != "" {
		if err := validateInstance(ctx, s.Client, config.Instance{
			BaseURL: settings.Prowlarr.BaseURL,
			APIKey:  settings.Prowlarr.APIKey,
		}, "prowlarr", "Prowlarr"); err != nil {
			problems = append(problems, fmt.Sprintf("Prowlarr: %v", err))
		}
	}
	if len(settings.SonarrSources()) == 0 && len(settings.RadarrSources()) == 0 {
		problems = append(problems, "enable at least one Sonarr or Radarr instance")
	}

	if len(problems) > 0 {
		return &pluginv1.TestConfigurationResponse{
			Ok:      false,
			Message: strings.Join(problems, "; "),
		}, nil
	}
	return &pluginv1.TestConfigurationResponse{Ok: true, Message: "All configured *arr endpoints responded with matching system/status."}, nil
}

func validateInstance(ctx context.Context, client *arr.Client, inst config.Instance, app, label string) error {
	if strings.TrimSpace(inst.BaseURL) == "" {
		return fmt.Errorf("%s: base URL is required", label)
	}
	if strings.TrimSpace(inst.APIKey) == "" {
		return fmt.Errorf("%s: API key is required", label)
	}
	_, err := client.Ping(ctx, inst.BaseURL, inst.APIKey, app)
	return err
}