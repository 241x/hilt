package workspace

import (
	"context"

	"github.com/241x/hilt/pkg/timestamp"
	"github.com/rs/zerolog"
)

type LocalWorkspace struct {
	logger zerolog.Logger
}

func NewLocal(logger zerolog.Logger) *LocalWorkspace {
	return &LocalWorkspace{logger: logger}
}

func (w *LocalWorkspace) Health(ctx context.Context) error {
	return nil
}

func (w *LocalWorkspace) TimestampNow(ctx context.Context) (*TimestampNowResult, error) {
	unix, formatted := timestamp.Now()
	return &TimestampNowResult{Unix: unix, Formatted: formatted}, nil
}

func (w *LocalWorkspace) TimestampToFormatted(ctx context.Context, ts int64) (string, error) {
	return timestamp.ToFormatted(ts), nil
}

func (w *LocalWorkspace) TimestampToTimestamp(ctx context.Context, formatted string) (int64, error) {
	return timestamp.ToTimestamp(formatted)
}

func (w *LocalWorkspace) Shutdown() error {
	w.logger.Info().Msg("local workspace shutdown")
	return nil
}

var _ Workspace = (*LocalWorkspace)(nil)
