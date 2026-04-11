package handler

import (
	"context"
	"envdash/internal/repo"
	"envdash/internal/response"
	"envdash/internal/service"
	"errors"
	"net/http"
)

// NewDashboardHandler creates an HTTP handler for dashboard endpoints
func NewDashboardHandler(prefix string, svc service.DashboardService) http.Handler {
	path := prefix + EndpointDashboard
	mux := http.NewServeMux()

	mux.HandleFunc(path+"/{registrationId}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		id := r.PathValue("registrationId")

		switch r.Method {
		case http.MethodGet:
			getDashboard(ctx, w, svc, id)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// getDashboard handles GET /dashboards/{registrationId}
func getDashboard(ctx context.Context, w http.ResponseWriter, svc service.DashboardService, id string) {
	result, err := svc.GetDashboard(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			response.WriteError(w, http.StatusNotFound)
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}
	// Return JSON response
	response.WriteJSON(w, http.StatusOK, result)
}
