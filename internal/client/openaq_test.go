package client

import (
	"envdash/internal/config"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAQClientImpl_GetAirQuality(t *testing.T) {
	server := fixtureProxy(t, "openaq", config.OpenAQAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewOpenAQClient(server.URL, config.OpenAQAPIKey.LookupOr("test-key"))
	client.now = func() time.Time { return time.Date(2026, 4, 9, 12, 0, 0, 0, time.UTC) }

	aq, err := client.GetAirQuality(t.Context(), 59.91, 10.75)
	require.NoError(t, err)
	require.NotEmpty(t, aq.Readings)

	for _, r := range aq.Readings {
		assert.NotEmpty(t, r.Parameter)
		assert.GreaterOrEqual(t, r.Value, 0.0)
	}
}

func TestOpenAQClientImpl_GetAirQuality_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetAirQuality(t.Context(), 62.0, 10.0)
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
}

func TestOpenAQClientImpl_GetAirQuality_Unauthorized(t *testing.T) {
	server := statusServer(http.StatusUnauthorized)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "bad-key")
	_, err := client.GetAirQuality(t.Context(), 62.0, 10.0)
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusUnauthorized, apiErr.StatusCode)
}

func TestOpenAQClientImpl_GetAirQuality_SendsAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "test-key", r.Header.Get("X-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	aq, err := client.GetAirQuality(t.Context(), 62.0, 10.0)
	require.NoError(t, err)
	assert.Empty(t, aq.Readings)
}

func TestOpenAQClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
