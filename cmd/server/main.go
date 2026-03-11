package main

import (
	"log"
	"net/http"

	"cloud-2/internal/handlers"
)

func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/envdash/v1/status/", handlers.StatusHandler)

	log.Println("Server running on :8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
