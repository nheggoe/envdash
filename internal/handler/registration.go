package handler

import (
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/response"
	"envdash/internal/service"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

// NewRegistrationHandler creates an HTTP handler for managing registration endpoints.
//
// # Paths
//   - GET POST `/registrations/`
//   - GET PUT DELETE `/registrations/{id}`
//
// More on ServerMux patterns: https://pkg.go.dev/net/http#hdr-Patterns-ServeMux
func NewRegistrationHandler(prefix string, svc service.RegistrationService, notifier service.Notifier) http.Handler {
	if svc == nil {
		panic("registration service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("%s/registrations/{$}", prefix), func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			register(w, r, svc, notifier)
		case http.MethodGet:
			getAllRegistrations(w, r, svc)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc(fmt.Sprintf("%s/registrations/{id}/{$}", prefix), func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getRegistration(w, r, svc)
		case http.MethodPut:
			updateRegistration(w, r, svc, notifier)
		case http.MethodDelete:
			deleteRegistration(w, r, svc, notifier)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	return mux
}

// register handles the creation of a new registration record using the provided service and writes the result as JSON.
func register(w http.ResponseWriter, r *http.Request, svc service.RegistrationService, notifier service.Notifier) {
	if !isJSON(r) {
		response.WriteError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	var reg model.Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	result, err := svc.Create(r.Context(), reg)
	if err != nil {
		slog.Error("Registration creation failed", "error", err)
		if errors.Is(err, service.ErrMissingCountry) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	notifier.Notify(r.Context(), model.EventRegister, reg.IsoCode)
	response.WriteJSON(w, http.StatusCreated, result)
}

// getRegistration retrieves a registration by ID and writes it as a JSON response or an error if something goes wrong.
func getRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
	id := r.PathValue("id")

	reg, err := svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, reg)
}

// getAllRegistrations retrieves all registration records using the provided service and writes them as a JSON response.
// Responds with 200 on success or 500 on internal errors.
func getAllRegistrations(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
	regs, err := svc.GetAll(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, regs)
}

// updateRegistration updates an existing registration by its ID using data from the request body.
// Responds with 200 on success, 400 for bad JSON or invalid data, 404 if not found, or 500 for internal errors.
func updateRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService, notifier service.Notifier) {
	if !isJSON(r) {
		response.WriteError(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	id := r.PathValue("id")

	var reg model.Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		response.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := svc.Update(r.Context(), id, reg)
	if err != nil {
		if errors.Is(err, service.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
			return
		}
		if errors.Is(err, service.ErrMissingCountry) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	notifier.Notify(r.Context(), model.EventChange, reg.IsoCode)
	w.WriteHeader(http.StatusOK)
}

// deleteRegistration handles the deletion of a registration record by its ID.
// Responds with 204 on success, 404 if not found, or 500 on internal errors.
func deleteRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService, notifier service.Notifier) {
	id := r.PathValue("id")

	err := svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, service.ErrRegistrationNotFound.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		slog.Debug("deleteRegistration", "err", err)
		return
	}

	notifier.Notify(r.Context(), model.EventDelete, "")
	w.WriteHeader(http.StatusNoContent)
}

// isJSON checks if the Content-Type header of the given HTTP request is "application/json".
func isJSON(r *http.Request) bool {
	// r.Header.Get(...) is case insensitive
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
