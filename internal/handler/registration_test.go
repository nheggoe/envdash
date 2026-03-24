package handler

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/response"
	"envdash/internal/service"
	"envdash/internal/tmpdb"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type noopNotificationRepo struct{}

func (n *noopNotificationRepo) GetNotificationByEvent(_ context.Context, _ string) ([]model.Notification, error) {
	return nil, nil
}

func setupRegistrationHandler(t *testing.T) http.Handler {
	t.Helper()
	repo := tmpdb.NewInMemoryRegistrationRepo()
	svc := service.NewRegistrationService(repo, &noopNotificationRepo{})
	return NewRegistrationHandler("", svc)
}

func doRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func doRequestWithContentType(t *testing.T, handler http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// createTestRegistration creates a registration and returns the decoded response.
func createTestRegistration(t *testing.T, handler http.Handler, body string) model.Registration {
	t.Helper()
	rec := doRequest(t, handler, http.MethodPost, "/registrations/", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup: expected 201, got %d", rec.Code)
	}
	var reg model.Registration
	if err := json.NewDecoder(rec.Body).Decode(&reg); err != nil {
		t.Fatalf("setup: failed to decode: %v", err)
	}
	return reg
}

func TestRegister(t *testing.T) {
	handler := setupRegistrationHandler(t)

	tests := []struct {
		name        string
		body        string
		contentType string
		wantStatus  int
	}{
		{
			name:        "valid registration",
			body:        `{"country":"Norway","isoCode":"NO","features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusCreated,
		},
		{
			name:        "valid with country only",
			body:        `{"country":"Norway","features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusCreated,
		},
		{
			name:        "missing country and isoCode",
			body:        `{"features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "invalid JSON",
			body:        `{invalid`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "wrong content type",
			body:        `{"country":"Norway","isoCode":"NO"}`,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequestWithContentType(t, handler, http.MethodPost, "/registrations/", tt.body, tt.contentType)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			if tt.wantStatus == http.StatusCreated {
				var result model.Registration
				if err := json.NewDecoder(rec.Body).Decode(&result); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if result.ID == "" {
					t.Error("expected non-empty ID")
				}
				if result.LastChange == "" {
					t.Error("expected non-empty LastChange")
				}
			}
		})
	}
}

func TestGetRegistration(t *testing.T) {
	handler := setupRegistrationHandler(t)
	created := createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO","features":{"temperature":true}}`)

	tests := []struct {
		name       string
		id         string
		wantStatus int
	}{
		{name: "existing", id: created.ID, wantStatus: http.StatusOK},
		{name: "not found", id: "nonexistent", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, handler, http.MethodGet, "/registrations/"+tt.id+"/", "")

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			if tt.wantStatus == http.StatusOK {
				var reg model.Registration
				if err := json.NewDecoder(rec.Body).Decode(&reg); err != nil {
					t.Fatalf("failed to decode: %v", err)
				}
				if reg.Country != "Norway" {
					t.Errorf("expected country Norway, got %s", reg.Country)
				}
			}
		})
	}
}

func TestGetAllRegistrations(t *testing.T) {
	handler := setupRegistrationHandler(t)

	// Empty list
	rec := doRequest(t, handler, http.MethodGet, "/registrations/", "")
	var regs []model.Registration
	_ = json.NewDecoder(rec.Body).Decode(&regs)
	if len(regs) != 0 {
		t.Errorf("expected empty list, got %d", len(regs))
	}

	// Add two registrations
	createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO"}`)
	createTestRegistration(t, handler, `{"country":"Sweden","isoCode":"SE"}`)

	rec = doRequest(t, handler, http.MethodGet, "/registrations/", "")
	var allRegs []model.Registration
	_ = json.NewDecoder(rec.Body).Decode(&allRegs)
	if len(allRegs) != 2 {
		t.Errorf("expected 2 registrations, got %d", len(allRegs))
	}
}

func TestUpdateRegistration(t *testing.T) {
	handler := setupRegistrationHandler(t)
	created := createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO"}`)

	tests := []struct {
		name        string
		id          string
		body        string
		contentType string
		wantStatus  int
	}{
		{
			name:        "valid update",
			id:          created.ID,
			body:        `{"country":"Sweden","isoCode":"SE","features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusOK,
		},
		{
			name:        "not found",
			id:          "nonexistent",
			body:        `{"country":"Sweden","isoCode":"SE"}`,
			contentType: "application/json",
			wantStatus:  http.StatusNotFound,
		},
		{
			name:        "missing country and isoCode",
			id:          created.ID,
			body:        `{"features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "wrong content type",
			id:          created.ID,
			body:        `{"country":"Sweden","isoCode":"SE"}`,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequestWithContentType(t, handler, http.MethodPut, "/registrations/"+tt.id+"/", tt.body, tt.contentType)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestDeleteRegistration(t *testing.T) {
	handler := setupRegistrationHandler(t)
	created := createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO"}`)

	tests := []struct {
		name       string
		id         string
		wantStatus int
	}{
		{name: "existing", id: created.ID, wantStatus: http.StatusNoContent},
		{name: "not found", id: "nonexistent", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, handler, http.MethodDelete, "/registrations/"+tt.id+"/", "")

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestMethodNotAllowed(t *testing.T) {
	handler := setupRegistrationHandler(t)

	rec := doRequestWithContentType(t, handler, http.MethodPatch, "/registrations/", "", "")

	if rec.Code != http.StatusMethodNotAllowed {
		var apiErr response.APIError
		_ = json.NewDecoder(rec.Body).Decode(&apiErr)
		t.Errorf("expected status %d, got %d (body: %+v)", http.StatusMethodNotAllowed, rec.Code, apiErr)
	}
}
