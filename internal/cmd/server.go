// @title           Hilt API
// @version         1.0
// @description     Hilt CLI tool server API documentation.

// @host      localhost
// @BasePath  /

package cmd

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/241x/hilt/internal/addr"
	"github.com/241x/hilt/internal/log"
	"github.com/241x/hilt/internal/server"
	"github.com/241x/hilt/internal/tool"
	"github.com/241x/hilt/internal/tool/timestamp"
	"github.com/spf13/cobra"
)

var serverHostURL string

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the hilt server",
	Long:  "Start the hilt HTTP server with platform-native IPC (unix socket / named pipe) or TCP.",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.New()

		registry := tool.NewRegistry()
		registry.Register(timestamp.New())

		host := serverHostURL
		if host == "" {
			host = addr.DefaultHost()
		}

		srv, err := server.New(server.Config{
			HostURL:  host,
			Registry: registry,
			Logger:   logger,
		})
		if err != nil {
			return fmt.Errorf("create server: %w", err)
		}

		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt)

		errCh := make(chan error, 1)
		go func() {
			errCh <- srv.Serve()
		}()

		select {
		case err := <-errCh:
			return err
		case <-sigCh:
			logger.Info().Msg("shutting down server")
			return srv.Shutdown()
		}
	},
}

func init() {
	serverCmd.Flags().StringVar(&serverHostURL, "host", "", "Server host URL (e.g. unix:///tmp/hilt.sock, tcp://127.0.0.1:8080)")
	rootCmd.AddCommand(serverCmd)
}
