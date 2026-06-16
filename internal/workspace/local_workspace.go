package workspace

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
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

func (w *LocalWorkspace) Subscribe(program *tea.Program) {
	w.logger.Info().Msg("local subscribe")
}

func (w *LocalWorkspace) Shutdown() error {
	w.logger.Info().Msg("local workspace shutdown")
	return nil
}

var _ Workspace = (*LocalWorkspace)(nil)
