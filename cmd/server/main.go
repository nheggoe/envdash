package main

import (
	"envdash/internal/config"
	"envdash/internal/router"
	"envdash/internal/router/middleware"
	"envdash/internal/server"
	"envdash/internal/service"
	"log"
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

	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
