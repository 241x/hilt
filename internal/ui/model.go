package ui

import (
	"github.com/241x/hilt/internal/ui/common"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	com *common.Common
}

func New(com *common.Common) *Model {
	return &Model{com: com}
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *Model) View() string {
	return "hilt"
}
