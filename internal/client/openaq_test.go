package client

import (
	"envdash/internal/config"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenAQClientImpl_GetAirQuality(t *testing.T) {
	server := fixtureProxy(t, "openaq", config.OpenAQAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewOpenAQClient(server.URL, config.OpenAQAPIKey.Get())
	aq, err := client.GetAirQuality(t.Context(), "NO")
	require.NoError(t, err)
	require.NotEmpty(t, aq.Readings)

	params := make(map[string]bool)
	for _, r := range aq.Readings {
		params[r.Parameter] = true
	}
	assert.True(t, params["pm25"] || params["pm10"], "expected at least one pm25 or pm10 reading")
}

func TestOpenAQClientImpl_GetAirQuality_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetAirQuality(t.Context(), "NO")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOpenAQAPI)
}

func TestOpenAQClientImpl_GetAirQuality_SendsAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "test-key", r.Header.Get("X-API-Key"))
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	aq, err := client.GetAirQuality(t.Context(), "NO")
	require.NoError(t, err)
	assert.Empty(t, aq.Readings)
}

func TestOpenAQClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
