package handler

import (
	"envdash/internal/response"
	"envdash/internal/service"
	"fmt"
	"net/http"
)

// NewStatusHandler creates an HTTP handler to expose a status endpoint,
// responds with service health
func NewStatusHandler(prefix string, health service.HealthService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("GET %s/status", prefix), serviceHealth(health))
	mux.HandleFunc(fmt.Sprintf("%s/status", prefix), func(w http.ResponseWriter, r *http.Request) {
		response.WriteError(w, http.StatusMethodNotAllowed)
	})
	return mux
}

func serviceHealth(healthService service.HealthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response.WriteJSON(w, http.StatusOK, healthService.ServiceHealth(r.Context()))
	}
}
