package client

import (
	"envdash/internal/config"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMeteoClientImpl_GetForecast(t *testing.T) {
	server := fixtureProxy(t, "meteo", config.OpenMeteoAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewMeteoClient(server.URL)
	temps, precs, err := client.GetForecast(t.Context(), 62.0, 10.0)
	require.NoError(t, err)

	assert.Len(t, temps, 168)
	assert.Len(t, precs, 168)
	assert.Equal(t, 2.7, temps[0])
	assert.Equal(t, 2.0, temps[1])
	assert.Equal(t, 1.6, temps[2])
	assert.Equal(t, 0.0, precs[0])
}

func TestMeteoClientImpl_GetForecast_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewMeteoClient(server.URL)
	_, _, err := client.GetForecast(t.Context(), 62.0, 10.0)
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
}

func TestMeteoClientImpl_GetForecast_MalformedJSON(t *testing.T) {
	server := fixtureServer([]byte(`{invalid`))
	defer server.Close()

	client := NewMeteoClient(server.URL)
	_, _, err := client.GetForecast(t.Context(), 62.0, 10.0)
	require.Error(t, err)
}

func TestMeteoClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewMeteoClient(server.URL)
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
