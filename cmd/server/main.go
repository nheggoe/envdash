package main

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/middleware"
	"envdash/internal/repository"
	"envdash/internal/response"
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
	slog.SetLogLoggerLevel(slog.LevelDebug)

	_ = godotenv.Overload()
	cfg := config.MustLoad()

	response.SetPrettyPrint(cfg.Response.PrettyPrint)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fs := repository.MustFirestore(ctx, cfg.Database)
	defer fs.Close()

	services := service.InitServices(cfg.Service, fs)

	chained := middleware.Chain(
		middleware.Recover,
		middleware.CleanURL,
		middleware.Logging,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

	if err := srv.Run(ctx); err != nil {
		slog.Error("Server error", "err", err)
	}
}
