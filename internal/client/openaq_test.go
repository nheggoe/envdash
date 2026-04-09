package client

import (
	"envdash/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAQClientImpl_GetLocations(t *testing.T) {
	server := fixtureProxy(t, "openaq", config.OpenAQAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewOpenAQClient(server.URL, config.OpenAQAPIKey.Get())
	locations, err := client.GetLocations(t.Context(), 60.47, 8.47)
	require.NoError(t, err)
	assert.Empty(t, locations)
}

func TestOpenAQClientImpl_GetLocations_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetLocations(t.Context(), 60.47, 8.47)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOpenAQAPI)
}

func TestOpenAQClientImpl_GetLocations_SendsAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "test-key", r.Header.Get("X-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetLocations(t.Context(), 60.47, 8.47)
	require.NoError(t, err)
}

func TestOpenAQClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
