package main

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/middleware"
	"envdash/internal/router"
	"envdash/internal/server"
	"envdash/internal/service"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelInfo) // change to DEBUG when debugging

	_ = godotenv.Overload()
	cfg := config.MustLoad()
	services := service.InitServices(cfg.Service)

	chained := middleware.Chain(
		middleware.Recover,
		middleware.CleanURL,
		middleware.Logging,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		slog.Error("Server error", "err", err)
	}
}
