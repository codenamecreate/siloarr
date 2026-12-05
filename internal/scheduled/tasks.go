package scheduled

import (
	"context"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"

	"github.com/codenamecreate/siloarr/internal/cache"
	"github.com/codenamecreate/siloarr/internal/digest"
)

// Server implements scheduled_task.v1 to refresh digest cache.
type Server struct {
	pluginv1.UnimplementedScheduledTaskServer
	Digest *digest.Service
	Cache  *cache.Store
}

func (s *Server) Run(ctx context.Context, _ *pluginv1.RunScheduledTaskRequest) (*pluginv1.RunScheduledTaskResponse, error) {
	if s.Digest != nil {
		_, _ = s.Digest.Refresh(ctx)
	}
	if s.Cache != nil {
		s.Cache.InvalidatePrefix("cal:")
		s.Cache.InvalidatePrefix("queue:")
		s.Cache.InvalidatePrefix("health:")
		s.Cache.InvalidatePrefix("wanted:")
	}
	return &pluginv1.RunScheduledTaskResponse{}, nil
}