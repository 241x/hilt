package workspace

import (
	"context"

	"github.com/241x/hilt/internal/tool"
	"github.com/241x/hilt/internal/tool/timestamp"
	"github.com/rs/zerolog"
)

type LocalWorkspace struct {
	logger   zerolog.Logger
	registry *tool.Registry
}

func NewLocal(logger zerolog.Logger) *LocalWorkspace {
	return &LocalWorkspace{logger: logger}
}

func (w *LocalWorkspace) SetRegistry(r *tool.Registry) {
	w.registry = r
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

func (w *LocalWorkspace) ListTools(ctx context.Context) ([]ToolInfo, error) {
	if w.registry == nil {
		return nil, nil
	}
	var tools []ToolInfo
	for _, t := range w.registry.All() {
		tools = append(tools, ToolInfo{Name: t.Name(), Description: t.Description()})
	}
	return tools, nil
}

func (w *LocalWorkspace) Shutdown() error {
	w.logger.Info().Msg("local workspace shutdown")
	return nil
}

var _ Workspace = (*LocalWorkspace)(nil)
