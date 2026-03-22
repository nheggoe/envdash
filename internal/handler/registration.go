package handler

import (
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/response"
	"envdash/internal/service"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

func NewRegistrationHandler(prefix string, svc service.RegistrationService) http.Handler {
	if svc == nil {
		panic("registration service cannot be nil, failed to initialize")
	}

	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("%s/registrations/{$}", prefix), func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			register(w, r, svc)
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
			updateRegistration(w, r, svc)
		case http.MethodDelete:
			deleteRegistration(w, r, svc)
		default:
			response.WriteError(w, http.StatusMethodNotAllowed)
		}
	})
	return mux
}

func register(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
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
		if errors.Is(err, service.ErrMissingCountry) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusCreated, result)
}

func getRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
	id := r.PathValue("id")

	reg, err := svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, reg)
}

func getAllRegistrations(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
	regs, err := svc.GetAll(r.Context())
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	response.WriteJSON(w, http.StatusOK, regs)
}

func updateRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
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
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}
		if errors.Is(err, service.ErrMissingCountry) {
			response.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func deleteRegistration(w http.ResponseWriter, r *http.Request, svc service.RegistrationService) {
	id := r.PathValue("id")

	err := svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, service.ErrRegistrationNotFound) {
			response.WriteError(w, http.StatusNotFound, "registration not found")
			return
		}
		response.WriteError(w, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
