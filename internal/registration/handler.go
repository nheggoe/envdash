package registration

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"envdash/internal/httpx"
)

const Endpoint = "/registrations"

// NewHandler creates an HTTP handler for managing registration endpoints.
//
// # Paths
//   - `/registrations/`
//   - `/registrations/{registrationId}`
//
// More on ServerMux patterns: https://pkg.go.dev/net/http#hdr-Patterns-ServeMux
func NewHandler(prefix string, svc *Service) http.Handler {
	if svc == nil {
		panic("registration handler: registration service cannot be nil")
	}

	mux := http.NewServeMux()
	path := prefix + Endpoint

	mux.HandleFunc(path+"/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		switch r.Method {
		case http.MethodPost:
			register(ctx, w, svc, r)
		case http.MethodGet:
			getAllRegistrations(ctx, w, svc)
		case http.MethodHead:
			headAllRegistrations(ctx, w, svc)
		case http.MethodDelete:
			deleteRegistrations(ctx, w, svc, r)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc(path+"/{registrationId}/{$}", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), httpx.DefaultTimeout)
		defer cancel()

		id := r.PathValue("registrationId")

		switch r.Method {
		case http.MethodGet:
			getRegistrationByID(ctx, w, svc, id)
		case http.MethodPut:
			replaceRegistrationByID(ctx, w, svc, r, id)
		case http.MethodPatch:
			updateRegistrationByID(ctx, w, svc, r, id)
		case http.MethodDelete:
			deleteRegistrationByID(ctx, w, svc, id)
		default:
			httpx.WriteError(w, http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// register handles the creation of a new registration record using the provided
// service and writes the result as JSON.
func register(ctx context.Context, w http.ResponseWriter, svc *Service, r *http.Request) {
	reg, decodeErr := httpx.DecodeJSON[Registration](r)
	if decodeErr != nil {
		httpx.WriteError(w, decodeErr.Status, decodeErr.Error())
		return
	}

	result, err := svc.Create(ctx, reg)
	if err != nil {
		if err, ok := errors.AsType[*ErrFailedRegistration](err); ok {
			httpx.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("registration creation failed", slog.Any("err", err))
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, result)
}

// getRegistrationByID retrieves a registration by ID and writes it as a JSON
// response or an error if something goes wrong.
func getRegistrationByID(ctx context.Context, w http.ResponseWriter, svc *Service, id string) {
	reg, err := svc.GetByID(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		default:
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	httpx.WriteJSON(w, http.StatusOK, reg)
}

// getAllRegistrations retrieves all registration records using the provided service and writes them as a JSON response.
// Responds with 200 on success or 500 on internal errors.
func getAllRegistrations(ctx context.Context, w http.ResponseWriter, svc *Service) {
	regs, err := svc.GetAll(ctx)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, regs)
}

func headAllRegistrations(ctx context.Context, w http.ResponseWriter, svc *Service) {
	if _, err := svc.GetAll(ctx); err != nil {
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

// replaceRegistrationByID replaces an existing registration by its ID using data from the request body.
// Responds with 200 on success, 400 for bad JSON or invalid data, 404 if not found, or 500 for internal errors.
func replaceRegistrationByID(ctx context.Context, w http.ResponseWriter, svc *Service, r *http.Request, id string) {
	reg, decodeErr := httpx.DecodeJSON[Registration](r)
	if decodeErr != nil {
		httpx.WriteError(w, decodeErr.Status, decodeErr.Error())
		return
	}

	if reg.ID != "" || reg.LastChange != "" {
		httpx.WriteError(w, http.StatusBadRequest, "id and lastChange must not be included in the request body")
		return
	}

	if err := svc.Set(ctx, id, reg); err != nil {
		if errFailedReg, ok := errors.AsType[*ErrFailedRegistration](err); ok {
			httpx.WriteError(w, http.StatusBadRequest, errFailedReg.Error())
			return
		} else if errors.Is(err, ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
			return
		}
		slog.Error("failed to replace registration",
			slog.String("id", id),
			slog.Any("err", err),
		)
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func updateRegistrationByID(ctx context.Context, w http.ResponseWriter, svc *Service, r *http.Request, id string) {
	patch, decodeErr := httpx.DecodeJSON[Patch](r)
	if decodeErr != nil {
		httpx.WriteError(w, decodeErr.Status, decodeErr.Error())
		return
	}

	fields := patch.ToFields()
	if len(fields) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	if err := svc.Update(ctx, id, fields); err != nil {
		if errFailedReg, ok := errors.AsType[*ErrFailedRegistration](err); ok {
			httpx.WriteError(w, http.StatusBadRequest, errFailedReg.Error())
			return
		} else if errors.Is(err, ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		slog.Error("failed to update registration",
			slog.String("id", id),
			slog.Any("err", err),
		)
		httpx.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// deleteRegistrationByID handles the deletion of a registration record by its ID.
// Responds with 204 on success, 404 if not found, or 500 on internal errors.
func deleteRegistrationByID(ctx context.Context, w http.ResponseWriter, svc *Service, id string) {

	if err := svc.Delete(ctx, id); err != nil {
		switch {
		case errors.Is(err, ErrNotFound):
			httpx.WriteError(w, http.StatusNotFound, ErrNotFound.Error())
		default:
			slog.Error("failed to delete registration",
				slog.String("id", id),
				slog.Any("err", err),
			)
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type deleteRegistrationsRequest struct {
	IDs []string `json:"ids"`
}

func deleteRegistrations(ctx context.Context, w http.ResponseWriter, svc *Service, r *http.Request) {
	req, decodeErr := httpx.DecodeJSON[deleteRegistrationsRequest](r)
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
			slog.Error("failed to batch delete registrations", slog.Any("err", err))
			httpx.WriteError(w, http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
