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
	locations, err := client.GetLocations(t.Context(), "NO")
	require.NoError(t, err)
	require.NotEmpty(t, locations)

	loc := locations[0]
	assert.Equal(t, 2947, loc.ID)
	assert.Equal(t, "Leiret", loc.Name)
	require.Len(t, loc.Sensors, 3)
	assert.Equal(t, "no2", loc.Sensors[0].Parameter.Name)
	assert.Equal(t, "pm10", loc.Sensors[1].Parameter.Name)
	assert.Equal(t, "pm25", loc.Sensors[2].Parameter.Name)
}

func TestOpenAQClientImpl_GetLatest(t *testing.T) {
	server := fixtureProxy(t, "openaq", config.OpenAQAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewOpenAQClient(server.URL, config.OpenAQAPIKey.Get())
	readings, err := client.GetLatest(t.Context(), 2947)
	require.NoError(t, err)
	require.Len(t, readings, 3)

	assert.Equal(t, 6255, readings[0].SensorsID)
	assert.Equal(t, 41.32537, readings[0].Value)
	assert.Equal(t, 6254, readings[2].SensorsID)
	assert.Equal(t, 7.339619, readings[2].Value)
}

func TestOpenAQClientImpl_GetLocations_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetLocations(t.Context(), "NO")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrOpenAQAPI)
}

func TestOpenAQClientImpl_GetLatest_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	_, err := client.GetLatest(t.Context(), 1)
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
	_, err := client.GetLocations(t.Context(), "NO")
	require.NoError(t, err)
}

func TestOpenAQClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewOpenAQClient(server.URL, "test-key")
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
