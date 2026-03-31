package handler

import (
	"envdash/internal/response"
	"envdash/internal/service"
	"fmt"
	"net/http"
)

// NewDashboardHandler creates an HTTP handler for dashboard endpoints
func NewDashboardHandler(prefix string, dashboard service.DashboardService) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc(fmt.Sprintf("%s/dashboards/{id}", prefix), func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getDashboard(dashboard)(w, r)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// getDashboard handles GET /dashboards/{id}
func getDashboard(dashboardService service.DashboardService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// Extract id from path
		id := r.PathValue("id")
		if id == "" {
			response.WriteError(w, http.StatusBadRequest)
			return
		}

		// Call service
		result, err := dashboardService.GetDashboard(r.Context(), id)
		if err != nil {
			response.WriteError(w, http.StatusNotFound)
			return
		}
		// Return JSON response
		response.WriteJSON(w, http.StatusOK, result)
	}
}
