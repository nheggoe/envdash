package server

import (
	"context"
	"envdash/internal/config"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type Server struct {
	http *http.Server
}

func New(cfg config.ServerConfig, handler http.Handler) *Server {
	return &Server{
		&http.Server{
			Addr:              ":" + cfg.Port,
			Handler:           handler,
			ReadHeaderTimeout: 5 * time.Second, //nolint:mnd
		},
	}
}

// Run starts the server and blocks until it receives a shutdown signal.
// It handles graceful shutdown automatically.
func (s *Server) Run() error {
	// Start server in a goroutine
	go func() {
		slog.Info("Server started", "addr", s.http.Addr)
		err := s.http.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	return s.shutdown()
}

// shutdown gracefully shuts down the server with a timeout.
func (s *Server) shutdown() error {
	slog.Info("Gracefully shutting down")
	const shutDownTimer = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutDownTimer)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}
	return nil
}
