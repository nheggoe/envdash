package handler

import (
	"context"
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
	if svc == nil {
		panic("notification service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	path := prefix + EndpointNotification

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodGet:
			listAllRegisteredWebhooks(ctx, w, svc)
		case http.MethodPost:
			registerNewWebhook(ctx, w, svc, decodeJSON[model.Notification](r))
		case http.MethodDelete:
			unregisterWebhooks(ctx, w, svc, decodeJSON[deleteNotificationsRequest](r))
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+"/{id}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		id := r.PathValue("id")

		switch r.Method {
		case http.MethodGet:
			getNotificationByID(ctx, w, svc, id)
		case http.MethodDelete:
			unregisterWebhookByID(ctx, w, svc, id)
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
func listAllRegisteredWebhooks(ctx context.Context, w http.ResponseWriter, svc service.NotificationService) {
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
func registerNewWebhook(ctx context.Context, w http.ResponseWriter, svc service.NotificationService, dec decodeResult[model.Notification]) {
	if err, ok := errors.AsType[*decodeError](dec.err); ok {
		response.WriteError(w, err.statusCode, err.message)
		return
	}

	notification := dec.result

	id, err := svc.Create(ctx, notification)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrInvalidURL), errors.Is(err, model.ErrMissingURL), errors.Is(err, model.ErrMissingEvent):
			response.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("failed to create new notification", "err", err)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	response.WriteJSON(w, http.StatusCreated, struct {
		ID string `json:"id"`
	}{ID: id})
}

// getNotificationByID retrieves a notification by its ID and writes it as a JSON
// response or returns an error.
//
// Returns:
// http.StatusOK on success data fetch
// http.StatusNotFound when the registration with said id is not found
// http.StatusInternalServerError otherwise
func getNotificationByID(ctx context.Context, w http.ResponseWriter, svc service.NotificationService, id string) {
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

// unregisterWebhookByID removes an existing webhook by its ID
//
// status code:
// http.StatusNoContent on successful deletion
// http.StatusNotFound when the registration with said id is not found
// http.StatusInternalServerError otherwise
func unregisterWebhookByID(ctx context.Context, w http.ResponseWriter, svc service.NotificationService, id string) {
	if err := svc.Delete(ctx, id); err != nil {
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
func unregisterWebhooks(ctx context.Context, w http.ResponseWriter, svc service.NotificationService, dec decodeResult[deleteNotificationsRequest]) {
	if err := dec.err; err != nil {
		response.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	req := dec.result

	if len(req.IDs) == 0 {
		response.WriteError(w, http.StatusBadRequest, "ids must not be empty")
		return
	}

	for _, id := range req.IDs {
		if id == "" {
			response.WriteError(w, http.StatusBadRequest, "ids must not contain empty values")
			return
		}
	}

	if err := svc.DeleteMany(ctx, req.IDs); err != nil {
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
