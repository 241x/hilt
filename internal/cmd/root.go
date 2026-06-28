package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/241x/hilt/internal/addr"
	"github.com/241x/hilt/internal/log"
	"github.com/241x/hilt/internal/workspace"
	"github.com/rs/zerolog"
	"github.com/spf13/cobra"
)

var hostURL string
var appWorkspace workspace.Workspace

var rootCmd = &cobra.Command{
	Use:   "hilt",
	Short: "Developer toolset",
	Long:  "hilt is a collection of developer tools. Run 'hilt [command] --help' for details.",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "server" || cmd.Name() == "webui" || cmd.Name() == "help" || cmd.Name() == "completion" {
			return nil
		}
		logger := log.New()
		ws, err := setupWorkspace(logger)
		if err != nil {
			return err
		}
		appWorkspace = ws
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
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

func ctx() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		select {
		case <-sigCh:
			cancel()
		case <-ctx.Done():
		}
		signal.Stop(sigCh)
	}()
	return ctx
}
