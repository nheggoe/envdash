package main

import (
	"envdash/internal/config"
	"envdash/internal/handlers"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg := config.MustLoad()

	mux := http.NewServeMux()

	mux.HandleFunc("/envdash/v1/status/", handlers.StatusHandler)

	port := cfg.Server.Port
	log.Printf("Server running on :%s", port)

	err := http.ListenAndServe(fmt.Sprintf(":%s", port), mux)
	if err != nil {
		log.Fatal(err)
	}
}
