package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"envdash/internal/httpx"
	"envdash/internal/store"
	"envdash/internal/util"
)

const Endpoint = "/auth"

func NewHandler(prefix string, svc *Service) http.Handler {
	if svc == nil {
		panic("authentication handler: authentication service cannot be nil")
	}

	mux := http.NewServeMux()
	path := prefix + Endpoint

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodPost:
			registerApiKey(ctx, w, svc, r)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+"/{apiKey}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		apiKey := r.PathValue("apiKey")

		switch r.Method {
		case http.MethodDelete:
			revokeApiKey(ctx, w, svc, apiKey)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func registerApiKey(ctx context.Context, w http.ResponseWriter, svc *Service, r *http.Request) {
	entry, decodeErr := httpx.DecodeJSON[Entry](r)
	if decodeErr != nil {
		httpx.WriteError(w, decodeErr.Status, decodeErr.Error())
		return
	}

	apiKey, err := svc.NewAPIKey(ctx, entry)
	if err != nil {
		if err, ok := errors.AsType[*ErrInvalidEntry](err); ok {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to create new api key", slog.Any("err", err))
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	resp := struct {
		Key       string `json:"key"`
		CreatedAt string `json:"createdAt"`
	}{
		Key:       apiKey,
		CreatedAt: util.FormatTime(time.Now()),
	}

	httpx.WriteJSON(w, http.StatusCreated, resp)
}

func revokeApiKey(ctx context.Context, w http.ResponseWriter, svc *Service, apiKey string) {
	if err := svc.RevokeAPIKey(ctx, apiKey); err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound)
		default:
			slog.Error("failed to revoke api key", slog.Any("err", err))
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
