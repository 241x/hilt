package cmd

import (
	"fmt"
	"os"

	"github.com/241x/hilt/internal/addr"
	"github.com/241x/hilt/internal/log"
	"github.com/241x/hilt/internal/ui"
	"github.com/241x/hilt/internal/ui/common"
	"github.com/241x/hilt/internal/workspace"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var (
	tuiMode     bool
	serverMode  bool
	hostURL     string
)

var rootCmd = &cobra.Command{
	Use:   "hilt",
	Short: "A CLI tool running in the terminal",
	Long:  "hilt is a command-line tool that runs in the terminal.",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.New()

		switch {
		case serverMode:
			return runServer(logger)
		case tuiMode:
			return runTUI(logger)
		default:
			fmt.Println("hilt")
			return nil
		}
	},
}

func init() {
	rootCmd.Flags().BoolVar(&tuiMode, "tui", false, "Start TUI mode")
	rootCmd.Flags().BoolVar(&serverMode, "server", false, "Start server mode")
	rootCmd.Flags().StringVar(&hostURL, "host", "", "Server host URL (e.g. unix:///tmp/hilt.sock, tcp://127.0.0.1:8080)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func resolveHost() string {
	if hostURL != "" {
		return hostURL
	}
	return addr.DefaultHost()
}

func setupWorkspace(logger zerolog.Logger) (workspace.Workspace, error) {
	if hostURL != "" {
		return workspace.NewClient(hostURL, logger)
	}
	return workspace.NewLocal(logger), nil
}

func runServer(logger zerolog.Logger) error {
	return fmt.Errorf("server mode not yet implemented")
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
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("tui: %w", err)
	}
	return nil
}
