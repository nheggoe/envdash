package handler

import (
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/service"
	"log/slog"
	"net/http"
)

// RegistrationHandler holds the references to the services
type RegistrationHandler struct {
	services *service.Services
}

func NewRegistrationHandler(svc *service.Services) *RegistrationHandler {
	return &RegistrationHandler{services: svc}
}

// HandlePost handles POST /registrations
func (h *RegistrationHandler) HandlePost(w http.ResponseWriter, r *http.Request) {
	var reg model.Registration

	// Decode JSON from body
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Store in Firestore via the repository
	id, err := h.services.Repo.SaveRegistration(r.Context(), reg)
	if err != nil {
		http.Error(w, "Failed to save registration", http.StatusInternalServerError)
		return
	}

	// Answer with the ID and 201 Created
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"id": id}); err != nil {
		slog.Error("Failed to encode JSON response", "err", err)
	}
}
