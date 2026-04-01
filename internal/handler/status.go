package handler

import (
	"context"
	"envdash/internal/response"
	"envdash/internal/service"
	"net/http"
)

// NewStatusHandler creates an HTTP handler to expose a status endpoint,
// responds with service health
func NewStatusHandler(prefix string, svc service.HealthService) http.Handler {
	if svc == nil {
		panic("health service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	path := prefix + EndpointStatus

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodGet:
			serviceHealth(ctx, w, svc)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func serviceHealth(ctx context.Context, w http.ResponseWriter, svc service.HealthService) {
	response.WriteJSON(w, http.StatusOK, svc.ServiceHealth(ctx))
}
