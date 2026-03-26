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
		case http.MethodDelete:
			unregisterWebhooks(w, r, svc)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc(prefix+EndpointNotification+"/{id}/{$}", func(w http.ResponseWriter, r *http.Request) {
		_ = r.PathValue("id")
		switch r.Method {
		case http.MethodGet:
			getNotification(w, r, svc)
		case http.MethodDelete:
			unregisterWebhook(w, r, svc)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	return mux
}

// listAllRegisteredWebhooks retrieves and sends a JSON response containing all
// registered webhooks using the given service.
//
// Returns:
// http.StatusOK on success data fetch
// http.StatusInternalServerError otherwise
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

// registerNewWebhook handles incoming requests to register a new webhook and
// persists it using the NotificationService. It decodes the request body into a
// model.Notification and validates required fields.
//
// Returns:
// http.StatusCreated on success registration with the `{id: <id>}` JSON body
// http.StatusBadRequest for invalid requests
// http.StatusInternalServerError otherwise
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

// getNotification retrieves a notification by its ID and writes it as a JSON
// response or returns an error.
//
// Returns:
// http.StatusOK on success data fetch
// http.StatusNotFound when the registration with said id is not found
// http.StatusInternalServerError otherwise
func getNotification(w http.ResponseWriter, r *http.Request, svc service.NotificationService) {
	ctx, cancel := context.WithTimeout(r.Context(), DefaultTimeout)
	defer cancel()

	id := r.PathValue("id")
	notification, err := svc.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotificationNotFound):
			response.WriteError(w, http.StatusNotFound, fmt.Sprintf("notification with id=%s not found", id))
		default:
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	response.WriteJSON(w, http.StatusOK, notification)
}

// unregisterWebhook removes an existing webhook by its ID
//
// status code:
// http.StatusNoContent on successful deletion
// http.StatusNotFound when the registration with said id is not found
// http.StatusInternalServerError otherwise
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

type deleteNotificationsRequest struct {
	IDs []string `json:"ids"`
}

// unregisterWebhooks removes multiple webhooks by IDs passed in request body.
//
// request body:
// {"ids":["id-1","id-2"]}
//
// status code:
// http.StatusNoContent on successful deletion
// http.StatusBadRequest for invalid request payload
// http.StatusNotFound when at least one registration id is not found
// http.StatusInternalServerError otherwise
func unregisterWebhooks(w http.ResponseWriter, r *http.Request, svc service.NotificationService) {
	var req deleteNotificationsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if len(req.IDs) == 0 {
		response.WriteError(w, http.StatusBadRequest, "ids must not be empty")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), DefaultTimeout)
	defer cancel()

	for _, id := range req.IDs {
		if id == "" {
			response.WriteError(w, http.StatusBadRequest, "ids must not contain empty values")
			return
		}
	}

	err := svc.DeleteMany(ctx, req.IDs)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotificationNotFound):
			response.WriteError(w, http.StatusNotFound, err.Error())
		default:
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
