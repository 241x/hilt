package cmd

import (
	"net/http"
	"os/exec"
	"runtime"

	"github.com/241x/hilt/internal/handler"
	"github.com/241x/hilt/internal/log"
	"github.com/241x/hilt/web"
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

		mux.Handle("GET /", http.FileServer(web.FS()))

		logger.Info().Str("addr", addr).Msg("webui server starting")

		url := "http://" + addr
		go openBrowser(url)

		return http.ListenAndServe(addr, mux)
	},
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

func init() {
	webuiCmd.Flags().StringVar(&webuiHost, "host", "", "Server host (default 127.0.0.1)")
	webuiCmd.Flags().StringVar(&webuiPort, "port", "", "Server port (default 9490)")
	rootCmd.AddCommand(webuiCmd)
}
