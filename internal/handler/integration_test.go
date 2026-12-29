//go:build integration

package handler

import (
	"encoding/json"
	"envdash/internal/config"
	"envdash/internal/firestore"
	"envdash/internal/model"
	"envdash/internal/service"
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupFirestoreEmulator creates a Firestore client connected to the emulator.
// Skips the test if FIRESTORE_EMULATOR_HOST is not set.
func setupFirestoreEmulator(t *testing.T) *firestore.Firestore {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST not set")
	}
	projectID, err := generateTestID()
	require.NoError(t, err)

	cfg := config.DatabaseConfig{
		FirebaseProjectID: fmt.Sprintf("test-project-%s", projectID),
	}
	fs, err := firestore.New(t.Context(), cfg)
	require.NoError(t, err)
	t.Cleanup(func() { fs.Close() })
	return fs
}

func setupRegistrationIntegration(t *testing.T) http.Handler {
	t.Helper()
	fs := setupFirestoreEmulator(t)
	notifSvc := service.NewNotificationService(firestore.NewNotificationRepo(fs))
	regSvc := service.NewRegistrationService(firestore.NewRegistrationRepo(fs), notifSvc, &stubCountryResolver{}, &noopCurrencyValidator{})
	return NewRegistrationHandler("", regSvc)
}

func setupNotificationIntegration(t *testing.T) http.Handler {
	t.Helper()
	fs := setupFirestoreEmulator(t)
	notifSvc := service.NewNotificationService(firestore.NewNotificationRepo(fs))
	return NewNotificationHandler("", notifSvc)
}

// TestIntegration_RegistrationLifecycle tests the full registration CRUD
// path through real Firestore: POST → GET → GET all → PUT → PATCH → DELETE.
func TestIntegration_RegistrationLifecycle(t *testing.T) {
	h := setupRegistrationIntegration(t)

	// POST — create (response only contains id + lastChange)
	rec := doRequest(t, h, http.MethodPost, "/registrations/", `{"country":"Norway","isoCode":"NO","features":{"temperature":true}}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	var created model.Registration
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&created))
	assert.NotEmpty(t, created.ID)
	assert.NotEmpty(t, created.LastChange)

	id := created.ID

	// GET by ID — verify full data persisted
	rec = doRequest(t, h, http.MethodGet, "/registrations/"+id+"/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var fetched model.Registration
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&fetched))
	assert.Equal(t, id, fetched.ID)
	assert.Equal(t, "Norway", fetched.Country)
	assert.Equal(t, "NO", fetched.IsoCode)
	assert.True(t, fetched.Features.Temperature)

	// GET all — should contain our registration
	rec = doRequest(t, h, http.MethodGet, "/registrations/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var all []model.Registration
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&all))
	assert.GreaterOrEqual(t, len(all), 1)

	// PUT — replace
	rec = doRequest(t, h, http.MethodPut, "/registrations/"+id+"/", `{"country":"Sweden","isoCode":"SE","features":{"precipitation":true}}`)
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doRequest(t, h, http.MethodGet, "/registrations/"+id+"/", "")
	var replaced model.Registration
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&replaced))
	assert.Equal(t, "Sweden", replaced.Country)
	assert.Equal(t, "SE", replaced.IsoCode)

	// PATCH — partial update
	rec = doRequest(t, h, http.MethodPatch, "/registrations/"+id+"/", `{"country":"Norway"}`)
	require.Equal(t, http.StatusOK, rec.Code)

	rec = doRequest(t, h, http.MethodGet, "/registrations/"+id+"/", "")
	var patched model.Registration
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&patched))
	assert.Equal(t, "Norway", patched.Country)

	// DELETE
	rec = doRequest(t, h, http.MethodDelete, "/registrations/"+id+"/", "")
	require.Equal(t, http.StatusNoContent, rec.Code)

	// GET after delete — 404
	rec = doRequest(t, h, http.MethodGet, "/registrations/"+id+"/", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// TestIntegration_NotificationLifecycle tests the full notification CRUD
// path through real Firestore: POST → GET → GET all → DELETE → DELETE many.
func TestIntegration_NotificationLifecycle(t *testing.T) {
	h := setupNotificationIntegration(t)

	// POST — create webhook
	rec := doRequest(t, h, http.MethodPost, "/notifications/", `{"url":"https://example.com/hook","event":"REGISTER","country":"NO"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	var createResp struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&createResp))
	assert.NotEmpty(t, createResp.ID)

	id := createResp.ID
	t.Cleanup(func() {
		doRequest(t, h, http.MethodDelete, "/notifications/"+id+"/", "")
	})

	// GET by ID
	rec = doRequest(t, h, http.MethodGet, "/notifications/"+id+"/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var fetched model.Notification
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&fetched))
	assert.Equal(t, id, fetched.ID)
	assert.Equal(t, "https://example.com/hook", fetched.URL)
	assert.Equal(t, model.EventRegister, fetched.Event)

	// GET all
	rec = doRequest(t, h, http.MethodGet, "/notifications/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var all []model.Notification
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&all))
	assert.GreaterOrEqual(t, len(all), 1)

	// DELETE single
	rec = doRequest(t, h, http.MethodDelete, "/notifications/"+id+"/", "")
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Verify deleted
	rec = doRequest(t, h, http.MethodGet, "/notifications/"+id+"/", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// TestIntegration_NotificationDeleteMany tests batch deletion through Firestore.
func TestIntegration_NotificationDeleteMany(t *testing.T) {
	h := setupNotificationIntegration(t)

	// Create two webhooks
	rec1 := doRequest(t, h, http.MethodPost, "/notifications/", `{"url":"https://example.com/a","event":"REGISTER"}`)
	rec2 := doRequest(t, h, http.MethodPost, "/notifications/", `{"url":"https://example.com/b","event":"CHANGE"}`)
	require.Equal(t, http.StatusCreated, rec1.Code)
	require.Equal(t, http.StatusCreated, rec2.Code)

	var resp1, resp2 struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.NewDecoder(rec1.Body).Decode(&resp1))
	require.NoError(t, json.NewDecoder(rec2.Body).Decode(&resp2))

	// DELETE many
	body := `{"ids":["` + resp1.ID + `","` + resp2.ID + `"]}`
	rec := doRequest(t, h, http.MethodDelete, "/notifications/", body)
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Both should be gone
	assert.Equal(t, http.StatusNotFound, doRequest(t, h, http.MethodGet, "/notifications/"+resp1.ID+"/", "").Code)
	assert.Equal(t, http.StatusNotFound, doRequest(t, h, http.MethodGet, "/notifications/"+resp2.ID+"/", "").Code)
}
