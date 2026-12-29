package notification

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"envdash/internal/httpx"
)

const Endpoint = "/notifications"

// Manager exposes the subscription operations used by the HTTP handler.
type Manager interface {
	Create(ctx context.Context, n Notification) (string, error)
	GetByID(ctx context.Context, id string) (Notification, error)
	GetAll(ctx context.Context) ([]Notification, error)
	Delete(ctx context.Context, id string) error
	DeleteMany(ctx context.Context, ids []string) error
}

// NewHandler creates an HTTP handler to manage notification-related
// endpoints. It supports operations for listing, retrieving, registering, and
// deleting webhooks.
func NewHandler(prefix string, svc Manager) http.Handler {
	if svc == nil {
		panic("notification service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	path := prefix + Endpoint

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodGet:
			listAllRegisteredWebhooks(ctx, w, svc)
		case http.MethodPost:
			registerNewWebhook(ctx, w, svc, r)
		case http.MethodDelete:
			unregisterWebhooks(ctx, w, svc, r)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+"/{notificationId}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		id := r.PathValue("notificationId")

		switch r.Method {
		case http.MethodGet:
			getNotificationByID(ctx, w, svc, id)
		case http.MethodDelete:
			unregisterWebhookByID(ctx, w, svc, id)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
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
func listAllRegisteredWebhooks(ctx context.Context, w http.ResponseWriter, svc Manager) {
	webhooks, err := svc.GetAll(ctx)
	if err != nil {
		slog.Error("failed to retrieve all webhooks", slog.Any("err", err))
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, webhooks)
}

// registerNewWebhook handles incoming requests to register a new webhook and
// persists it through the manager. It decodes the request body into a
// Notification and validates required fields.
//
// Returns:
// http.StatusCreated on success registration with the `{id: <id>}` JSON body
// http.StatusBadRequest for invalid requests
// http.StatusInternalServerError otherwise
func registerNewWebhook(ctx context.Context, w http.ResponseWriter, svc Manager, r *http.Request) {
	notification, decodeErr := httpx.DecodeJSON[Notification](r)
	if decodeErr != nil {
		httpx.WriteError(w, decodeErr.Status, decodeErr.Error())
		return
	}

	id, err := svc.Create(ctx, notification)
	if err != nil {
		if err, ok := errors.AsType[*ErrInvalidNotification](err); ok {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		slog.Error("failed to create new notification", slog.Any("err", err))
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, struct {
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
func getNotificationByID(ctx context.Context, w http.ResponseWriter, svc Manager, id string) {
	notification, err := svc.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, fmt.Sprintf("notification with id=%s not found", id))
		default:
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, notification)
}

// unregisterWebhookByID removes an existing webhook by its ID
//
// status code:
// http.StatusNoContent on successful deletion
// http.StatusNotFound when the registration with said id is not found
// http.StatusInternalServerError otherwise
func unregisterWebhookByID(ctx context.Context, w http.ResponseWriter, svc Manager, id string) {
	if err := svc.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, fmt.Sprintf("notification with id=%s not found", id))
		default:
			httpx.WriteError(w, http.StatusInternalServerError)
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
func unregisterWebhooks(ctx context.Context, w http.ResponseWriter, svc Manager, r *http.Request) {
	req, decodeErr := httpx.DecodeJSON[deleteNotificationsRequest](r)
	if decodeErr != nil {
		httpx.WriteError(w, http.StatusBadRequest, decodeErr.Error())
		return
	}

	if len(req.IDs) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "ids must not be empty")
		return
	}

	if slices.Contains(req.IDs, "") {
		httpx.WriteError(w, http.StatusBadRequest, "ids must not contain empty values")
		return
	}

	if err := svc.DeleteMany(ctx, req.IDs); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, err.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
