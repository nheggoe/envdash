package server

import (
	"context"
	"envdash/internal/config"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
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
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		slog.Info("server started", slog.String("addr", s.http.Addr))
		err := s.http.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return s.shutdown()
	}
}

// shutdown gracefully shuts down the server with a timeout.
func (s *Server) shutdown() error {
	slog.Info("gracefully shutting down")
	const shutDownTimer = 10 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), shutDownTimer)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}
	return nil
}
