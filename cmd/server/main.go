package main

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/firestore"
	"envdash/internal/handler"
	"envdash/internal/job"
	"envdash/internal/middleware"
	"envdash/internal/response"
	"envdash/internal/router"
	"envdash/internal/server"
	"envdash/internal/service"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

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

	response.SetPrettyPrint(cfg.Response.PrettyPrint)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fs, err := firestore.New(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer fs.Close()

	repos := fs.InitRepositories()
	services := service.InitServices(cfg.Client, repos, fs)
	services.Health.ProbeUpstream(ctx)

	cachePurger := job.NewCachePurger(cfg.Job.CachePurgeInterval, repos.Cache)
	go cachePurger.Start(ctx)

	chained := middleware.Chain(
		middleware.JSONNotFound,
		middleware.SetRequestID,
		middleware.Logging,
		middleware.AppendSlash,
		middleware.NewAuthenticationMiddleWare(services.Authentication, cfg.Router, handler.EndpointAuth, handler.EndpointStatus, handler.EndpointSpec),
		middleware.Recover,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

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
