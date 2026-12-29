package handler

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/response"
	"envdash/internal/service"
	"envdash/internal/util"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

func NewAuthenticationHandler(prefix string, svc service.AuthenticationService) http.Handler {
	check := util.MustNotNil("authentication handler")
	check("authentication service", svc)

	mux := http.NewServeMux()
	path := prefix + EndpointAuth

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodPost:
			registerApiKey(ctx, w, svc, decodeJSON[model.AuthEntry](r))
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+"/{apiKey}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		apiKey := r.PathValue("apiKey")

		switch r.Method {
		case http.MethodDelete:
			revokeApiKey(ctx, w, svc, apiKey)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

func registerApiKey(ctx context.Context, w http.ResponseWriter, svc service.AuthenticationService, dec decodeResult[model.AuthEntry]) {
	if err, ok := errors.AsType[*decodeError](dec.err); ok {
		response.WriteError(w, err.statusCode, err.message)
		return
	}

	entry := dec.result

	apiKey, err := svc.NewAPIKey(ctx, entry)
	if err != nil {
		if err, ok := errors.AsType[*model.ErrInvalidAuthEntry](err); ok {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to create new api key", slog.Any("err", err))
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	resp := struct {
		Key       string `json:"key"`
		CreatedAt string `json:"createdAt"`
	}{
		Key:       apiKey,
		CreatedAt: util.FormatTime(time.Now()),
	}

	response.WriteJSON(w, http.StatusCreated, resp)
}

func revokeApiKey(ctx context.Context, w http.ResponseWriter, svc service.AuthenticationService, apiKey string) {
	if err := svc.RevokeAPIKey(ctx, apiKey); err != nil {
		switch {
		case errors.Is(err, repo.ErrNotFound):
			response.WriteError(w, http.StatusNotFound)
		default:
			slog.Error("failed to revoke api key", slog.Any("err", err))
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
