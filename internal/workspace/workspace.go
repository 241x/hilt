package workspace

import (
	"context"
)

type Workspace interface {
	Health(ctx context.Context) error
	Shutdown() error
}
