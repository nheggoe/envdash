package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPClient_Probe_ReturnsUpstreamStatusWithoutError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, DefaultTimeOut)

	statusCode, err := client.Probe(t.Context(), "test", "/health")
	require.NoError(t, err)
	assert.Equal(t, http.StatusServiceUnavailable, statusCode)
}

func TestStatusFromProbe_FallsBackToServiceUnavailableOnProbeFailure(t *testing.T) {
	assert.Equal(t, http.StatusServiceUnavailable, statusFromProbe(0, fmt.Errorf("dial tcp timeout")))
	assert.Equal(t, http.StatusServiceUnavailable, statusFromProbe(http.StatusServiceUnavailable, nil))
	assert.Equal(t, http.StatusOK, statusFromProbe(http.StatusOK, nil))
}
