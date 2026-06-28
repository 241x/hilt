package cmd

import (
	"net/http"

	"github.com/241x/hilt/internal/handler"
	"github.com/241x/hilt/internal/log"
	"github.com/spf13/cobra"
)

var webuiHost string
var webuiPort string

var webuiCmd = &cobra.Command{
	Use:   "webui",
	Short: "Start web UI server",
	Long:  "Start the web UI server and open browser.",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.New()

		host := webuiHost
		if host == "" {
			host = "127.0.0.1"
		}
		port := webuiPort
		if port == "" {
			port = "9490"
		}
		addr := host + ":" + port

		mux := http.NewServeMux()
		handler.RegisterTimestampRoutes(mux)
		handler.RegisterJSONRoutes(mux)
		handler.RegisterData2SQLRoutes(mux)
		handler.RegisterSQLParserRoutes(mux)
		handler.RegisterCrontabRoutes(mux)
		mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<!DOCTYPE html><meta charset="utf-8"><title>hilt</title><h1>hilt</h1><p>coming soon</p>`))
		})

		logger.Info().Str("addr", addr).Msg("webui server starting")
		return http.ListenAndServe(addr, mux)
	},
}

func init() {
	webuiCmd.Flags().StringVar(&webuiHost, "host", "", "Server host (default 127.0.0.1)")
	webuiCmd.Flags().StringVar(&webuiPort, "port", "", "Server port (default 9490)")
	rootCmd.AddCommand(webuiCmd)
}
