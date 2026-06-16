package cmd

import (
	"net/http"

	"github.com/241x/hilt/internal/log"
	"github.com/spf13/cobra"
)

var uiHostURL string

var uiCmd = &cobra.Command{
	Use:   "ui",
	Short: "Start web UI server",
	Long:  "Start the web UI HTTP server for serving the frontend application.",
	RunE: func(cmd *cobra.Command, args []string) error {
		logger := log.New()

		host := uiHostURL
		if host == "" {
			host = "127.0.0.1:9091"
		}

		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<h1>hilt UI</h1><p>Coming soon</p>"))
		})

		logger.Info().Str("addr", host).Msg("UI server starting")
		return http.ListenAndServe(host, mux)
	},
}

func init() {
	uiCmd.Flags().StringVar(&uiHostURL, "host", "", "UI server host URL (default 127.0.0.1:9091)")
	rootCmd.AddCommand(uiCmd)
}
