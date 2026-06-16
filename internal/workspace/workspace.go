package workspace

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

type Workspace interface {
	Health(ctx context.Context) error
	Subscribe(program *tea.Program)
	Shutdown() error
}
