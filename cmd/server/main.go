package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"envdash/internal/app"
	"envdash/internal/cache"
	"envdash/internal/config"
	"envdash/internal/httpx"
	"envdash/internal/server"
	"envdash/internal/store"

	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server failed", slog.Any("err", err))
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load()
	// Use the selected format even when configuration fails to load.
	var level slog.LevelVar
	configureLogging(&level, config.LogFormat.LookupOrDefault())
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	level.Set(cfg.Server.LogLevel)

	httpx.SetPrettyPrint(cfg.Response.PrettyPrint)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.New(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	application := app.New(cfg.Client, db)
	application.Health.ProbeUpstream(ctx)

	purger := cache.NewPurger(cfg.Job.CachePurgeInterval, application.Cache)
	go purger.Start(ctx)

	srv := server.New(cfg.Server, application.Handler(cfg.Router))
	return srv.Run(ctx)
}

func configureLogging(level slog.Leveler, format string) {
	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if strings.EqualFold(format, "json") {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}
	slog.SetDefault(slog.New(handler))
}
