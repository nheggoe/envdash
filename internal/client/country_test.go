package client

import (
	"envdash/internal/config"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupCachedProxy(t *testing.T) *httptest.Server {
	t.Helper()
	return fixtureProxy(t, "country", config.CountryAPIURL.LookupOrDefault())
}

func TestCountryClientImpl_GetByCodes(t *testing.T) {
	server := setupCachedProxy(t)
	defer server.Close()

	client := NewCountriesClient(server.URL)
	countries, err := client.GetByCodes(t.Context(), "NO")
	require.NoError(t, err)
	require.Len(t, countries, 1)

	no := countries[0]
	assert.Equal(t, "Norway", no.Name.Common)
	assert.Equal(t, "NO", no.CCA2)
	assert.Equal(t, []float64{62.0, 10.0}, no.LatLng)
	assert.Equal(t, []string{"Oslo"}, no.Capital)
	assert.Equal(t, 5379475, no.Population)
	assert.Equal(t, 323802.0, no.Area)
	assert.Contains(t, no.Currencies, "NOK")
}

func TestCountryClientImpl_GetByName(t *testing.T) {
	server := setupCachedProxy(t)
	defer server.Close()

	client := NewCountriesClient(server.URL)
	se, err := client.GetByName(t.Context(), "Sweden")
	require.NoError(t, err)

	assert.Equal(t, "Sweden", se.Name.Common)
	assert.Equal(t, "SE", se.CCA2)
	assert.Equal(t, []float64{62.0, 15.0}, se.LatLng)
	assert.Equal(t, []string{"Stockholm"}, se.Capital)
	assert.Equal(t, 10353442, se.Population)
	assert.Equal(t, 450295.0, se.Area)
	assert.Contains(t, se.Currencies, "SEK")
}

func TestCountryClientImpl_GetByCodes_NotFound(t *testing.T) {
	server := statusServer(http.StatusNotFound)
	defer server.Close()

	client := NewCountriesClient(server.URL)
	_, err := client.GetByCodes(t.Context(), "XX")
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}

func TestCountryClientImpl_GetByCodes_EmptyResponse(t *testing.T) {
	server := fixtureServer([]byte("[]"))
	defer server.Close()

	client := NewCountriesClient(server.URL)
	_, err := client.GetByCodes(t.Context(), "XX")
	require.Error(t, err)

	_, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.ErrorIs(t, err, ErrCountryNotFound)
}

func TestCountryClientImpl_Status(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       int
	}{
		{name: "healthy upstream", statusCode: http.StatusOK, want: http.StatusOK},
		{name: "unhealthy upstream", statusCode: http.StatusServiceUnavailable, want: http.StatusServiceUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := statusServer(tt.statusCode)
			defer server.Close()

			client := NewCountriesClient(server.URL)
			assert.Equal(t, tt.want, client.Status(t.Context()))
		})
	}
}
