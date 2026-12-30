package client

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixtureServer returns an httptest.Server that serves the given JSON body with 200 OK.
func fixtureServer(body []byte) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
}

// statusServer returns an httptest.Server that responds with the given status code.
func statusServer(code int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
	}))
}

func TestHTTPClient_Get_ReturnsUpstreamStatus(t *testing.T) {
	server := statusServer(http.StatusServiceUnavailable)
	defer server.Close()

	client := NewHTTPClient(server.URL, DefaultTimeout)

	res, err := client.Get(t.Context(), "/health")
	require.NoError(t, err)
	defer res.Body.Close()
	assert.Equal(t, http.StatusServiceUnavailable, res.StatusCode)
}
