package router

import (
	"envdash/internal/config"
	"envdash/internal/handler"
	"envdash/internal/service"
	"fmt"
	"net/http"
)

func New(cfg config.RouterConfig, services service.Services) http.Handler {
	mux := http.NewServeMux()

	regHandler := handler.NewRegistrationHandler(&services)
	// Register the route for POST
	mux.HandleFunc(fmt.Sprintf("POST %s/registrations", cfg.Prefix), regHandler.HandlePost)

	mux.Handle(fmt.Sprintf("%s/status", cfg.Prefix), handler.NewStatusHandler(cfg.Prefix, services.Health))
	return mux
}
