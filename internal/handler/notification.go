package handler

import (
	"context"
	"envdash/internal/response"
	"envdash/internal/service"
	"log/slog"
	"net/http"
)

// NewNotificationHandler creates an HTTP handler to manage notification-related
// endpoints. It supports operations for listing, retrieving, registering, and
// deleting webhooks.
func NewNotificationHandler(prefix string, svc service.NotificationService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(prefix+EndpointNotification+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("endpoint matched")
		switch r.Method {
		case http.MethodGet:
			listAllRegisteredWebhooks(w, r, svc)
		case http.MethodPost:
			// TODO registerANewWebhook
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc(prefix+EndpointNotification+"/{id}/{$}", func(w http.ResponseWriter, r *http.Request) {
		_ = r.PathValue("id")
		switch r.Method {
		case http.MethodGet:
			// TODO retrieve a specific webhook
		case http.MethodDelete:
			// TODO deleteAWebhook registration
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	return mux
}

// listAllRegisteredWebhooks retrieves and sends a JSON response containing all registered webhooks using the given service.
func listAllRegisteredWebhooks(w http.ResponseWriter, r *http.Request, svc service.NotificationService) {
	ctx, cancel := context.WithTimeout(r.Context(), DefaultTimeout)
	defer cancel()

	webhooks, err := svc.GetAll(ctx)
	if err != nil {
		slog.Error("failed to retrieve all webhooks", "err", err)
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, webhooks)
}
