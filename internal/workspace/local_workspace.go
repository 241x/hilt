package workspace

import (
	"context"

	"github.com/rs/zerolog"
)

type LocalWorkspace struct {
	logger zerolog.Logger
}

func NewLocal(logger zerolog.Logger) *LocalWorkspace {
	return &LocalWorkspace{logger: logger}
}

func (w *LocalWorkspace) Health(ctx context.Context) error {
	w.logger.Info().Msg("local health check")
	return nil
}

func (w *LocalWorkspace) Shutdown() error {
	w.logger.Info().Msg("local workspace shutdown")
	return nil
}

var _ Workspace = (*LocalWorkspace)(nil)
