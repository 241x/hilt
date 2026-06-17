package workspace

import "context"

type TimestampNowResult struct {
	Unix      int64  `json:"unix"`
	Formatted string `json:"formatted"`
}

type Workspace interface {
	Health(ctx context.Context) error
	Shutdown() error

	TimestampNow(ctx context.Context) (*TimestampNowResult, error)
	TimestampToFormatted(ctx context.Context, ts int64) (string, error)
	TimestampToTimestamp(ctx context.Context, formatted string) (int64, error)
}
