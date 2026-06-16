package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/241x/hilt/internal/addr"
	"github.com/241x/hilt/internal/log"
	"github.com/241x/hilt/internal/ui"
	"github.com/241x/hilt/internal/ui/common"
	"github.com/241x/hilt/internal/workspace"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var hostURL string

var rootCmd = &cobra.Command{
	Use:   "hilt",
	Short: "A CLI tool running in the terminal",
	Long:  "hilt is a command-line tool that runs in the terminal.",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.New()
		return runTUI(logger)
	},
}

func init() {
	rootCmd.Flags().StringVar(&hostURL, "host", "", "Server host URL (overrides default when HILT_CLIENT_SERVER=1)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func useClientServer() bool {
	v, _ := strconv.ParseBool(os.Getenv("HILT_CLIENT_SERVER"))
	return v
}

func setupWorkspace(logger zerolog.Logger) (workspace.Workspace, error) {
	if !useClientServer() {
		return workspace.NewLocal(logger), nil
	}

	host := hostURL
	if host == "" {
		host = addr.DefaultHost()
	}

	if err := waitForServer(host); err != nil {
		return nil, fmt.Errorf("server not reachable at %s: %w", host, err)
	}

	return workspace.NewClient(host, logger)
}

func runTUI(logger zerolog.Logger) error {
	ws, err := setupWorkspace(logger)
	if err != nil {
		return fmt.Errorf("setup workspace: %w", err)
	}
	defer ws.Shutdown()

	com := &common.Common{Workspace: ws}
	model := ui.New(com)

	program := tea.NewProgram(model, tea.WithAltScreen())
	ws.Subscribe(program)
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}
