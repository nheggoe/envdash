package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"envdash/internal/config"
)

type stubAuthenticator struct {
	calls int
}

func (a *stubAuthenticator) Authenticate(_ context.Context, key string) error {
	a.calls++
	if key != "valid" {
		return ErrInvalidKey
	}
	return nil
}

func TestMiddleware(t *testing.T) {
	for _, tc := range []struct {
		name, path, key string
		status, calls   int
	}{
		{"public", "/api/status/", "", http.StatusNoContent, 0},
		{"missing key", "/api/registrations/", "", http.StatusUnauthorized, 0},
		{"invalid key", "/api/registrations/", "invalid", http.StatusUnauthorized, 1},
		{"valid key", "/api/registrations/", "valid", http.StatusNoContent, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			authenticator := &stubAuthenticator{}
			wrap := Middleware(authenticator, config.RouterConfig{Prefix: "/api"}, "/status")
			handler := wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tc.path, nil)
			if tc.key != "" {
				req.Header.Set("X-API-Key", tc.key)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code)
			require.Equal(t, tc.calls, authenticator.calls)
			if tc.status == http.StatusUnauthorized {
				require.Equal(t, `ApiKey realm="envdash"`, rec.Header().Get("WWW-Authenticate"))
			} else {
				require.Empty(t, rec.Header().Get("WWW-Authenticate"))
			}
		})
	}
}
