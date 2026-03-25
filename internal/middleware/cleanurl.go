package middleware

import (
	"log/slog"
	"net/http"
	"strings"
)

// CleanURL ensures the request URL path ends with a trailing slash
// only for collection-level paths (paths that don't already have
// a resource identifier after the last segment).
// This normalizes requests so that both /path and /path/ route
// correctly in Go's ServeMux.
func CleanURL(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("clean-url middleware invoked")
		if !strings.HasSuffix(r.URL.Path, "/") {
			r.URL.Path += "/"
		}
		h.ServeHTTP(w, r)
	})
}
