package main

import (
	"envdash/internal/config"
	"envdash/internal/router"
	"envdash/internal/server"
	"log"
)

func main() {
	cfg := config.MustLoad()
	mux := router.New(cfg)
	srv := server.New(cfg.Server, mux)

	if err := srv.Run(); err != nil {
		log.Fatal(err)
	}
}
