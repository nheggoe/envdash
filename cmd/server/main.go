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

	// Load the .env file
	_ = godotenv.Load("../../.env")

	cfg := config.MustLoad()

	services := service.InitServices(context.Background(), cfg.Service)

	// Makes sure that the Firestore client is closed when the program stops.
	defer services.Repo.Close()

	chained := middleware.Chain(
		middleware.Logging,
		middleware.Recover,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		slog.Error("Server error", "err", err)
	}
}
