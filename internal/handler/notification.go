package handler

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/response"
	"envdash/internal/service"
	"errors"
	"fmt"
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
			registerNewWebhook(w, r, svc)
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
			unregisterWebhook(w, r, svc)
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

func registerNewWebhook(w http.ResponseWriter, r *http.Request, svc service.NotificationService) {
	var notification model.Notification
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), DefaultTimeout)
	defer cancel()

	id, err := svc.Create(ctx, notification)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrBadURL), errors.Is(err, service.ErrMissingURL), errors.Is(err, service.ErrMissingEvent):
			response.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("failed to create new notification", "err", err)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	response.WriteJSON(w, http.StatusCreated, struct {
		ID string `json:"id"`
	}{id})
}

func unregisterWebhook(w http.ResponseWriter, r *http.Request, svc service.NotificationService) {
	ctx, cancel := context.WithTimeout(r.Context(), DefaultTimeout)
	defer cancel()

	id := r.PathValue("id")
	err := svc.Delete(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotificationNotFound):
			response.WriteError(w, http.StatusNotFound, fmt.Sprintf("registration with id=%s not found", id))
		default:
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
