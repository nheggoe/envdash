package health

import (
	"context"
	"net/http"

	"envdash/internal/httpx"
)

const Endpoint = "/status"

// NewHandler creates an HTTP handler to expose a status endpoint,
// responds with service health
func NewHandler(prefix string, svc *Service) http.Handler {
	if svc == nil {
		panic("health service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	path := prefix + Endpoint

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodGet:
			serviceHealth(ctx, w, svc)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func serviceHealth(ctx context.Context, w http.ResponseWriter, svc *Service) {
	httpx.WriteJSON(w, http.StatusOK, svc.ServiceHealth(ctx))
}
