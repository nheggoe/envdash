package main

import (
	"envdash/internal/config"
	"envdash/internal/router"
	"envdash/internal/router/middleware"
	"envdash/internal/server"
	"log"
)

func main() {
	cfg := config.MustLoad()

	chained := middleware.Chain(
		middleware.Logging,
		middleware.Recover,
	)
	mux := chained(router.New(cfg))
	srv := server.New(cfg.Server, mux)

	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
