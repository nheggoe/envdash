package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json/v2"
	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repo"
	"envdash/internal/response"
	"envdash/internal/service"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==================== stub ====================

type inMemoryRegistrationRepo struct {
	data map[string]model.Registration
}

func (r *inMemoryRegistrationRepo) Set(_ context.Context, id string, reg model.Registration) error {
	if _, ok := r.data[id]; !ok {
		return repo.ErrNotFound
	}
	reg.ID = id
	r.data[id] = reg
	return nil
}

func newInMemoryRegistrationRepo() *inMemoryRegistrationRepo {
	return &inMemoryRegistrationRepo{data: make(map[string]model.Registration)}
}

func (r *inMemoryRegistrationRepo) Create(_ context.Context, reg model.Registration) (string, error) {
	id, err := generateTestID()
	if err != nil {
		return "", err
	}
	reg.ID = id
	r.data[id] = reg
	return id, nil
}

func (r *inMemoryRegistrationRepo) Get(_ context.Context, id string) (model.Registration, error) {
	reg, ok := r.data[id]
	if !ok {
		return model.Registration{}, repo.ErrNotFound
	}
	return reg, nil
}

func (r *inMemoryRegistrationRepo) GetAll(_ context.Context) ([]model.Registration, error) {
	regs := make([]model.Registration, 0, len(r.data))
	for _, reg := range r.data {
		regs = append(regs, reg)
	}
	return regs, nil
}

func (r *inMemoryRegistrationRepo) Update(_ context.Context, id string, fields map[string]any) error {
	reg, ok := r.data[id]
	if !ok {
		return repo.ErrNotFound
	}
	if v, exists := fields["country"]; exists {
		reg.Country, _ = v.(string)
	}
	if v, exists := fields["isoCode"]; exists {
		reg.IsoCode, _ = v.(string)
	}
	r.data[id] = reg
	return nil
}

func (r *inMemoryRegistrationRepo) Delete(_ context.Context, id string) error {
	if _, ok := r.data[id]; !ok {
		return repo.ErrNotFound
	}
	delete(r.data, id)
	return nil
}

func (r *inMemoryRegistrationRepo) DeleteMany(_ context.Context, ids []string) error {
	for _, id := range ids {
		if _, ok := r.data[id]; !ok {
			return fmt.Errorf("%w %q", repo.ErrNotFound, id)
		}
	}
	for _, id := range ids {
		delete(r.data, id)
	}
	return nil
}

var _ repo.RegistrationRepo = (*inMemoryRegistrationRepo)(nil)

func generateTestID() (string, error) {
	b := make([]byte, 8) //nolint:mnd
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type stubCountryResolver struct{}

func (r *stubCountryResolver) GetByCode(_ context.Context, code string) (model.Country, error) {
	countries := map[string]model.Country{
		"NO": {Name: struct {
			Common string `json:"common"`
		}{Common: "Norway"}, CCA2: "NO"},
		"SE": {Name: struct {
			Common string `json:"common"`
		}{Common: "Sweden"}, CCA2: "SE"},
	}
	c, ok := countries[code]
	if !ok {
		return model.Country{}, &client.APIError{Service: "country", Err: fmt.Errorf("%w: %q", client.ErrCountryNotFound, code)}
	}
	return c, nil
}

func (r *stubCountryResolver) GetByName(_ context.Context, name string) (model.Country, error) {
	countries := map[string]model.Country{
		"Norway": {Name: struct {
			Common string `json:"common"`
		}{Common: "Norway"}, CCA2: "NO"},
		"Sweden": {Name: struct {
			Common string `json:"common"`
		}{Common: "Sweden"}, CCA2: "SE"},
	}
	c, ok := countries[name]
	if !ok {
		return model.Country{}, &client.APIError{Service: "country", Err: fmt.Errorf("%w: %q", client.ErrCountryNotFound, name)}
	}
	return c, nil
}

type noopCurrencyValidator struct{}

func (v *noopCurrencyValidator) Validate(context.Context, ...string) error { return nil }

// ==================== test ====================

func setupRegistrationHandler(t *testing.T) http.Handler {
	t.Helper()
	inMemoryRepo := newInMemoryRegistrationRepo()
	svc := service.NewRegistrationService(inMemoryRepo, service.NoopNotifier(), &stubCountryResolver{}, &noopCurrencyValidator{})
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
	if err := json.UnmarshalRead(rec.Body, &reg); err != nil {
		t.Fatalf("setup: failed to decode: %v", err)
	}
	return reg
}

func TestRegistrationHandler_Register(t *testing.T) {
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
			name:        "mismatched country and isoCode",
			body:        `{"country":"Norway","isoCode":"SE","features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "duplicate field",
			body:        `{"country":"Norway","country":"Sweden","features":{"temperature":true}}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "second JSON value",
			body:        `{"country":"Norway","features":{"temperature":true}} {}`,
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
				if err := json.UnmarshalRead(rec.Body, &result); err != nil {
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

func TestRegistrationHandler_Register_InvalidISOCodeMessage(t *testing.T) {
	handler := setupRegistrationHandler(t)

	rec := doRequestWithContentType(
		t,
		handler,
		http.MethodPost,
		"/registrations/",
		`{"isoCode":"j","features":{"temperature":true,"airQuality":true,"targetCurrencies":["EUR","USD","SEK","CNY"]}}`,
		"application/json",
	)

	require.Equal(t, http.StatusBadRequest, rec.Code)

	var apiErr response.APIError
	require.NoError(t, json.UnmarshalRead(rec.Body, &apiErr))
	assert.Equal(t, `isoCode "j" is invalid`, apiErr.Message)
}

func TestRegistrationHandler_GetByID(t *testing.T) {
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
				if err := json.UnmarshalRead(rec.Body, &reg); err != nil {
					t.Fatalf("failed to decode: %v", err)
				}
				if reg.Country != "Norway" {
					t.Errorf("expected country Norway, got %s", reg.Country)
				}
			}
		})
	}
}

func TestRegistrationHandler_GetAll(t *testing.T) {
	handler := setupRegistrationHandler(t)

	// Empty list
	rec := doRequest(t, handler, http.MethodGet, "/registrations/", "")
	require.Equal(t, "[]", rec.Body.String())

	// Add two registrations
	createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO"}`)
	createTestRegistration(t, handler, `{"country":"Sweden","isoCode":"SE"}`)

	rec = doRequest(t, handler, http.MethodGet, "/registrations/", "")
	var allRegs []model.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &allRegs))
	if len(allRegs) != 2 {
		t.Errorf("expected 2 registrations, got %d", len(allRegs))
	}
}

func TestRegistrationHandler_Head(t *testing.T) {
	handler := setupRegistrationHandler(t)
	createTestRegistration(t, handler, `{"country":"Norway","isoCode":"NO"}`)

	rec := doRequest(t, handler, http.MethodHead, "/registrations/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("expected empty body, got %q", rec.Body.String())
	}
}

func TestRegistrationHandler_Update(t *testing.T) {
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
		{
			name:        "id and lastChange in body are rejected",
			id:          created.ID,
			body:        `{"id":"other","lastChange":"20250301 09:15","country":"Sweden","isoCode":"SE"}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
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

func TestRegistrationHandler_Patch(t *testing.T) {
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
			name:        "valid patch country",
			id:          created.ID,
			body:        `{"country":"Sweden"}`,
			contentType: "application/json",
			wantStatus:  http.StatusOK,
		},
		{
			name:        "not found",
			id:          "nonexistent",
			body:        `{"country":"Sweden"}`,
			contentType: "application/json",
			wantStatus:  http.StatusNotFound,
		},
		{
			name:        "empty patch",
			id:          created.ID,
			body:        `{}`,
			contentType: "application/json",
			wantStatus:  http.StatusBadRequest,
		},
		{
			name:        "wrong content type",
			id:          created.ID,
			body:        `{"country":"Sweden"}`,
			contentType: "text/plain",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequestWithContentType(t, handler, http.MethodPatch, "/registrations/"+tt.id+"/", tt.body, tt.contentType)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

func TestRegistrationHandler_Delete(t *testing.T) {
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

func TestRegistrationHandler_MethodNotAllowed(t *testing.T) {
	handler := setupRegistrationHandler(t)

	rec := doRequestWithContentType(t, handler, http.MethodPatch, "/registrations/", "", "")

	if rec.Code != http.StatusMethodNotAllowed {
		var apiErr response.APIError
		_ = json.UnmarshalRead(rec.Body, &apiErr)
		t.Errorf("expected status %d, got %d (body: %+v)", http.StatusMethodNotAllowed, rec.Code, apiErr)
	}
}
