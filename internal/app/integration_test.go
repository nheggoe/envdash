//go:build integration

package app

import (
	"crypto/rand"
	"encoding/json/v2"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"envdash/internal/config"
	"envdash/internal/notification"
	"envdash/internal/registration"
	"envdash/internal/store"
)

// setupFirestoreEmulator creates a Firestore client connected to the emulator.
// Skips the test if FIRESTORE_EMULATOR_HOST is not set.
func setupFirestoreEmulator(t *testing.T) *store.DB {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST not set")
	}
	projectID := strings.ToLower(rand.Text())

	cfg := config.DatabaseConfig{
		FirebaseProjectID: "test-" + projectID[:20],
	}
	fs, err := store.New(t.Context(), cfg)
	require.NoError(t, err)
	t.Cleanup(func() { fs.Close() })
	return fs
}

// TestIntegration_RegistrationLifecycle tests the full registration CRUD
// path through real Firestore: POST → GET → GET all → PUT → PATCH → DELETE.
func TestIntegration_RegistrationLifecycle(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})

	// POST — create (response only contains id + lastChange)
	rec := app.Request(t, http.MethodPost, "/registrations/", `{"country":"Norway","isoCode":"NO","features":{"temperature":true}}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	var created registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &created))
	assert.NotEmpty(t, created.ID)
	assert.NotEmpty(t, created.LastChange)

	id := created.ID

	// GET by ID — verify full data persisted
	rec = app.Request(t, http.MethodGet, "/registrations/"+id+"/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var fetched registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &fetched))
	assert.Equal(t, id, fetched.ID)
	assert.Equal(t, "Norway", fetched.Country)
	assert.Equal(t, "NO", fetched.IsoCode)
	assert.True(t, fetched.Features.Temperature)

	// GET all — should contain our registration
	rec = app.Request(t, http.MethodGet, "/registrations/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var all []registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &all))
	assert.GreaterOrEqual(t, len(all), 1)

	// PUT — replace
	rec = app.Request(t, http.MethodPut, "/registrations/"+id+"/", `{"country":"Sweden","isoCode":"SE","features":{"precipitation":true}}`)
	require.Equal(t, http.StatusOK, rec.Code)

	rec = app.Request(t, http.MethodGet, "/registrations/"+id+"/", "")
	var replaced registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &replaced))
	assert.Equal(t, "Sweden", replaced.Country)
	assert.Equal(t, "SE", replaced.IsoCode)

	// PATCH — partial update
	rec = app.Request(t, http.MethodPatch, "/registrations/"+id+"/", `{"country":"Norway"}`)
	require.Equal(t, http.StatusOK, rec.Code)

	rec = app.Request(t, http.MethodGet, "/registrations/"+id+"/", "")
	var patched registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &patched))
	assert.Equal(t, "Norway", patched.Country)

	// DELETE
	rec = app.Request(t, http.MethodDelete, "/registrations/"+id+"/", "")
	require.Equal(t, http.StatusNoContent, rec.Code)

	// GET after delete — 404
	rec = app.Request(t, http.MethodGet, "/registrations/"+id+"/", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// TestIntegration_NotificationLifecycle tests the full notification CRUD
// path through real Firestore: POST → GET → GET all → DELETE → DELETE many.
func TestIntegration_NotificationLifecycle(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})

	// POST — create webhook
	rec := app.Request(t, http.MethodPost, "/notifications/", `{"url":"https://example.com/hook","event":"REGISTER","country":"NO"}`)
	require.Equal(t, http.StatusCreated, rec.Code)

	var createResp struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.UnmarshalRead(rec.Body, &createResp))
	assert.NotEmpty(t, createResp.ID)

	id := createResp.ID
	t.Cleanup(func() {
		app.Request(t, http.MethodDelete, "/notifications/"+id+"/", "")
	})

	// GET by ID
	rec = app.Request(t, http.MethodGet, "/notifications/"+id+"/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var fetched notification.Notification
	require.NoError(t, json.UnmarshalRead(rec.Body, &fetched))
	assert.Equal(t, id, fetched.ID)
	assert.Equal(t, "https://example.com/hook", fetched.URL)
	assert.Equal(t, notification.EventRegister, fetched.Event)

	// GET all
	rec = app.Request(t, http.MethodGet, "/notifications/", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var all []notification.Notification
	require.NoError(t, json.UnmarshalRead(rec.Body, &all))
	assert.GreaterOrEqual(t, len(all), 1)

	// DELETE single
	rec = app.Request(t, http.MethodDelete, "/notifications/"+id+"/", "")
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Verify deleted
	rec = app.Request(t, http.MethodGet, "/notifications/"+id+"/", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

// TestIntegration_NotificationDeleteMany tests batch deletion through Firestore.
func TestIntegration_NotificationDeleteMany(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})

	// Create two webhooks
	rec1 := app.Request(t, http.MethodPost, "/notifications/", `{"url":"https://example.com/a","event":"REGISTER"}`)
	rec2 := app.Request(t, http.MethodPost, "/notifications/", `{"url":"https://example.com/b","event":"CHANGE"}`)
	require.Equal(t, http.StatusCreated, rec1.Code)
	require.Equal(t, http.StatusCreated, rec2.Code)

	var resp1, resp2 struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.UnmarshalRead(rec1.Body, &resp1))
	require.NoError(t, json.UnmarshalRead(rec2.Body, &resp2))

	// DELETE many
	body := `{"ids":["` + resp1.ID + `","` + resp2.ID + `"]}`
	rec := app.Request(t, http.MethodDelete, "/notifications/", body)
	require.Equal(t, http.StatusNoContent, rec.Code)

	// Both should be gone
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, "/notifications/"+resp1.ID+"/", "").Code)
	assert.Equal(t, http.StatusNotFound, app.Request(t, http.MethodGet, "/notifications/"+resp2.ID+"/", "").Code)
}

func TestIntegration_PublicAndProtectedRoutes(t *testing.T) {
	app := newSpecApp(t, specAppOptions{Prefix: "/custom"})
	key := app.apiKey
	app.apiKey = ""
	require.Equal(t, http.StatusUnauthorized, app.Request(t, http.MethodGet, "/registrations", "").Code)
	require.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, "/status", "").Code)
	ui := app.Request(t, http.MethodGet, "/spec", "")
	require.Equal(t, http.StatusOK, ui.Code)
	require.Contains(t, ui.Body.String(), "/custom/spec/openapi.yaml")
	spec := app.Request(t, http.MethodGet, "/spec/openapi.yaml", "")
	require.Equal(t, http.StatusOK, spec.Code)
	require.Contains(t, spec.Body.String(), "openapi:")

	app.apiKey = key
	require.Equal(t, http.StatusOK, app.Request(t, http.MethodGet, "/registrations", "").Code)
	require.Equal(t, http.StatusNoContent, app.Request(t, http.MethodDelete, "/auth/"+key, "").Code)
	revoked := app.Request(t, http.MethodGet, "/registrations", "")
	require.Equal(t, http.StatusUnauthorized, revoked.Code)
	require.Equal(t, `ApiKey realm="envdash"`, revoked.Header().Get("WWW-Authenticate"))
	require.JSONEq(t, `{"status":401,"error":"Unauthorized","message":"invalid api key"}`, revoked.Body.String())
}
