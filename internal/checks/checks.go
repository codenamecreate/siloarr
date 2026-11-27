package checks

import (
	"context"
	"fmt"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/codenamefez/siloarr/internal/arr"
	"github.com/codenamefez/siloarr/internal/config"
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
	if settings.Sonarr.Enabled {
		if err := validateInstance(ctx, s.Client, settings.Sonarr, "Sonarr"); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if settings.Radarr.Enabled {
		if err := validateInstance(ctx, s.Client, settings.Radarr, "Radarr"); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if !settings.Sonarr.Enabled && !settings.Radarr.Enabled {
		problems = append(problems, "enable Sonarr and/or Radarr")
	}

	if len(problems) > 0 {
		return &pluginv1.TestConfigurationResponse{
			Ok:      false,
			Message: strings.Join(problems, "; "),
		}, nil
	}
	return &pluginv1.TestConfigurationResponse{Ok: true}, nil
}

func validateInstance(ctx context.Context, client *arr.Client, inst config.Instance, label string) error {
	if strings.TrimSpace(inst.BaseURL) == "" {
		return fmt.Errorf("%s: base URL is required", label)
	}
	if strings.TrimSpace(inst.APIKey) == "" {
		return fmt.Errorf("%s: API key is required", label)
	}
	if err := client.Ping(ctx, inst.BaseURL, inst.APIKey); err != nil {
		return fmt.Errorf("%s: %v", label, err)
	}
	return nil
}