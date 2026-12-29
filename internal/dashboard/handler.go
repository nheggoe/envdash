package dashboard

import (
	"context"
	"errors"
	"net/http"

	"envdash/internal/httpx"
	"envdash/internal/store"
)

const Endpoint = "/dashboards"

// Reader supplies the dashboard requested by the HTTP handler.
type Reader interface {
	GetDashboard(ctx context.Context, id string) (Dashboard, error)
}

// NewHandler creates an HTTP handler for dashboard endpoints
func NewHandler(prefix string, svc Reader) http.Handler {
	path := prefix + Endpoint
	mux := http.NewServeMux()

	mux.HandleFunc(path+"/{registrationId}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		id := r.PathValue("registrationId")

		switch r.Method {
		case http.MethodGet:
			getDashboard(ctx, w, svc, id)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// getDashboard handles GET /dashboards/{registrationId}
func getDashboard(ctx context.Context, w http.ResponseWriter, svc Reader, id string) {
	result, err := svc.GetDashboard(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound)
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}
	// Return JSON response
	httpx.WriteJSON(w, http.StatusOK, result)
}
