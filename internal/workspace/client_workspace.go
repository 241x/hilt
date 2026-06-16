package workspace

import (
	"context"
	"fmt"

	"github.com/241x/hilt/internal/client"
	"github.com/rs/zerolog"
)

type ClientWorkspace struct {
	client *client.Client
	logger zerolog.Logger
}

func NewClient(hostURL string, logger zerolog.Logger) (*ClientWorkspace, error) {
	c, err := client.New(hostURL)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}
	return &ClientWorkspace{client: c, logger: logger}, nil
}

func (w *ClientWorkspace) Health(ctx context.Context) error {
	resp, err := w.client.Get(ctx, "/v1/health")
	if err != nil {
		return fmt.Errorf("health check: %w", err)
	}
	defer resp.Body.Close()
	return nil
}

func (w *ClientWorkspace) Shutdown() error {
	w.logger.Info().Msg("client workspace shutdown")
	return nil
}

var _ Workspace = (*ClientWorkspace)(nil)
