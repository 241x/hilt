package server

import (
	"context"
	"net"
	"net/http"
	"time"

	netutil "github.com/241x/hilt/internal/net"
	"github.com/rs/zerolog"
)

type Server struct {
	logger zerolog.Logger
	h      *http.Server
	mux    *http.ServeMux
	ln     net.Listener
}

type Config struct {
	HostURL string
	Logger  zerolog.Logger
}

func New(cfg Config) (*Server, error) {
	mux := http.NewServeMux()
	s := &Server{
		logger: cfg.Logger,
		mux:    mux,
	}

	s.h = &http.Server{
		Handler: mux,
	}

	s.registerRoutes()

	ln, err := netutil.Listen(cfg.HostURL)
	if err != nil {
		return nil, err
	}
	s.ln = ln

	return s, nil
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /v1/health", s.handleHealth)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) Serve() error {
	s.logger.Info().Str("addr", s.ln.Addr().String()).Msg("server starting")
	return s.h.Serve(s.ln)
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.h.Shutdown(ctx)
}
