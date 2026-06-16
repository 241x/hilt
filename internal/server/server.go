package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/241x/hilt/internal/addr"
	netutil "github.com/241x/hilt/internal/net"
	"github.com/241x/hilt/internal/tool"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/rs/zerolog"
)

type Server struct {
	logger   zerolog.Logger
	h        *http.Server
	mux      *http.ServeMux
	ln       net.Listener
	backend  *Backend
	registry *tool.Registry
	scheme   string
	sockPath string
}

type Config struct {
	HostURL  string
	Registry *tool.Registry
	Logger   zerolog.Logger
}

func New(cfg Config) (*Server, error) {
	u, err := addr.ParseHostURL(cfg.HostURL)
	if err != nil {
		return nil, fmt.Errorf("parse host URL: %w", err)
	}

	b := &Backend{
		events: newEventBus(),
	}

	mux := http.NewServeMux()
	s := &Server{
		logger:   cfg.Logger,
		mux:      mux,
		backend:  b,
		registry: cfg.Registry,
		scheme:   u.Scheme,
	}

	if u.Scheme == "unix" {
		s.sockPath = u.Host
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
	s.mux.HandleFunc("GET /v1/events", s.handleEvents)

	if s.registry != nil {
		for _, t := range s.registry.All() {
			for _, route := range t.Routes() {
				s.mux.HandleFunc(route.Path, route.Handler)
			}
		}
	}

	s.mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ch, id := s.backend.events.subscribe()
	defer s.backend.events.unsubscribe(id)

	for {
		select {
		case <-r.Context().Done():
			return
		case data, ok := <-ch:
			if !ok {
				return
			}
			w.Write([]byte("data: "))
			w.Write(data)
			w.Write([]byte("\n\n"))
			flusher.Flush()
		}
	}
}

func (s *Server) Serve() error {
	s.logger.Info().Str("addr", s.ln.Addr().String()).Msg("server starting")
	return s.h.Serve(s.ln)
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.h.Shutdown(ctx); err != nil {
		return err
	}

	if s.sockPath != "" {
		os.Remove(s.sockPath)
	}

	return nil
}

func (s *Server) Backend() *Backend {
	return s.backend
}
