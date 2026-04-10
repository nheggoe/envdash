package client

import (
	"envdash/internal/config"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNominatimClientImpl_Search(t *testing.T) {
	server := fixtureProxy(t, "nominatim", config.NominatimAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewNominatimClient(server.URL)
	lat, lon, err := client.Search(t.Context(), "Oslo")
	require.NoError(t, err)

	assert.InDelta(t, 59.9133301, lat, 0.0001)
	assert.InDelta(t, 10.7389701, lon, 0.0001)
}

func TestNominatimClientImpl_Search_EmptyQuery(t *testing.T) {
	client := NewNominatimClient("http://unused")
	_, _, err := client.Search(t.Context(), "")
	require.Error(t, err)

	_, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.ErrorIs(t, err, ErrNominatimEmptyQuery)
}

func TestNominatimClientImpl_Search_NoResults(t *testing.T) {
	server := fixtureServer([]byte(`[]`))
	defer server.Close()

	client := NewNominatimClient(server.URL)
	_, _, err := client.Search(t.Context(), "nonexistent")
	require.Error(t, err)

	_, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.ErrorIs(t, err, ErrNominatimNoResults)
}

func TestNominatimClientImpl_Search_BadStatus(t *testing.T) {
	server := statusServer(http.StatusInternalServerError)
	defer server.Close()

	client := NewNominatimClient(server.URL)
	_, _, err := client.Search(t.Context(), "Oslo")
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusInternalServerError, apiErr.StatusCode)
}

func TestNominatimClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewNominatimClient(server.URL)
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
