package main

import (
	"context"
	"envdash/internal/config"
	"envdash/internal/middleware"
	"envdash/internal/router"
	"envdash/internal/server"
	"envdash/internal/service"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.MustLoad()

	services := service.InitServices(cfg.Service)

	chained := middleware.Chain(
		middleware.Logging,
		middleware.Recover,
	)

	mux := chained(router.New(cfg.Router, services))
	srv := server.New(cfg.Server, mux)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
