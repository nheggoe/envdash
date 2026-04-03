package handler

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/response"
	"envdash/internal/service"
	"errors"
	"log/slog"
	"net/http"
)

// NewRegistrationHandler creates an HTTP handler for managing registration endpoints.
//
// # Paths
//   - `/registrations/`
//   - `/registrations/{id}`
//
// More on ServerMux patterns: https://pkg.go.dev/net/http#hdr-Patterns-ServeMux
func NewRegistrationHandler(prefix string, svc service.RegistrationService) http.Handler {
	if svc == nil {
		panic("registration service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	path := prefix + EndpointRegistration

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), defaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodPost:
			register(ctx, w, svc, decodeJSON[model.Registration](r))
		case http.MethodGet:
			getAllRegistrations(ctx, w, svc)
		case http.MethodHead:
			headAllRegistrations(ctx, w, svc)
		case http.MethodDelete:
			deleteRegistrations(ctx, w, svc, decodeJSON[deleteRegistrationsRequest](r))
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
			getRegistrationByID(ctx, w, svc, id)
		case http.MethodPut:
			replaceRegistrationByID(ctx, w, svc, decodeJSON[model.Registration](r), id)
		case http.MethodPatch:
			updateRegistrationByID(ctx, w, svc, decodeJSON[model.RegistrationPatch](r), id)
		case http.MethodDelete:
			deleteRegistrationByID(ctx, w, svc, id)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// register handles the creation of a new registration record using the provided
// service and writes the result as JSON.
func register(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, dec decodeResult[model.Registration]) {
	if err, ok := errors.AsType[*decodeError](dec.err); ok {
		response.WriteError(w, err.statusCode, err.message)
		return
	}

	reg := dec.result

	result, err := svc.Create(ctx, reg)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMissingCountry),
			errors.Is(err, service.ErrInvalidCountry),
			errors.Is(err, service.ErrCountryMismatch):
			response.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("Registration creation failed", "error", err)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	response.WriteJSON(w, http.StatusCreated, result)
}

// getRegistrationByID retrieves a registration by ID and writes it as a JSON
// response or an error if something goes wrong.
func getRegistrationByID(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, id string) {
	reg, err := svc.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRegistrationNotFound):
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
		default:
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	response.WriteJSON(w, http.StatusOK, reg)
}

// getAllRegistrations retrieves all registration records using the provided service and writes them as a JSON response.
// Responds with 200 on success or 500 on internal errors.
func getAllRegistrations(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService) {
	regs, err := svc.GetAll(ctx)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, regs)
}

func headAllRegistrations(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService) {
	if _, err := svc.GetAll(ctx); err != nil {
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

// replaceRegistrationByID replaces an existing registration by its ID using data from the request body.
// Responds with 200 on success, 400 for bad JSON or invalid data, 404 if not found, or 500 for internal errors.
func replaceRegistrationByID(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, dec decodeResult[model.Registration], id string) {
	if err, ok := errors.AsType[*decodeError](dec.err); ok {
		response.WriteError(w, err.statusCode, err.message)
		return
	}

	reg := dec.result
	if reg.ID != "" || reg.LastChange != "" {
		response.WriteError(w, http.StatusBadRequest, "id and lastChange must not be included in the request body")
		return
	}

	if err := svc.Set(ctx, id, reg); err != nil {
		switch {
		case errors.Is(err, service.ErrRegistrationNotFound):
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
		case errors.Is(err, service.ErrMissingCountry),
			errors.Is(err, service.ErrInvalidCountry),
			errors.Is(err, service.ErrCountryMismatch):
			response.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error(
				"failed to replace registration",
				"id", id,
				"err", err,
			)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

func updateRegistrationByID(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, dec decodeResult[model.RegistrationPatch], id string) {
	if err, ok := errors.AsType[*decodeError](dec.err); ok {
		response.WriteError(w, err.statusCode, err.message)
		return
	}

	fields := dec.result.ToFields()
	if len(fields) == 0 {
		response.WriteError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	if err := svc.Update(ctx, id, fields); err != nil {
		switch {
		case errors.Is(err, service.ErrRegistrationNotFound):
			response.WriteError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, service.ErrMissingCountry),
			errors.Is(err, service.ErrInvalidCountry),
			errors.Is(err, service.ErrCountryMismatch):
			response.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("failed to update registration", "id", id, "err", err)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusOK)
}

// deleteRegistrationByID handles the deletion of a registration record by its ID.
// Responds with 204 on success, 404 if not found, or 500 on internal errors.
func deleteRegistrationByID(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, id string) {

	if err := svc.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, service.ErrRegistrationNotFound):
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
		default:
			slog.Error(
				"failed to delete registration",
				"id", id,
				"err", err,
			)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type deleteRegistrationsRequest struct {
	IDs []string `json:"ids"`
}

func deleteRegistrations(ctx context.Context, w http.ResponseWriter, svc service.RegistrationService, dec decodeResult[deleteRegistrationsRequest]) {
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
		case errors.Is(err, service.ErrRegistrationNotFound):
			response.WriteError(w, http.StatusNotFound, err.Error())
		default:
			slog.Error("failed to batch delete registrations", "err", err)
			response.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
