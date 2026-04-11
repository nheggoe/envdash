package middleware

import (
	"net/http"
	"strings"
)

// AppendSlash ensures the request URL path ends with a trailing slash. This
// normalizes requests so that both /path and /path/ route correctly in Go's
// ServeMux.
//
// Without this middleware, a handler registered with a trailing slash pattern
// like "/path/{id}/" would redirect requests to "/path/{id}" with a 301
// (http.StatusMovedPermanently), causing unnecessary round-trips.
//
// All handler patterns should also use the {$} suffix to prevent overly
// greedy matching on trailing slashes:
//
//	mux.HandleFunc("/path/{id}/{$}", handler)
//
// Without {$}, the pattern "/path/{id}/" would also match
// "/path/expected/unexpected". See [net/http.ServeMux] for details.
func AppendSlash(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/") {
			r.URL.Path += "/"
		}

		next.ServeHTTP(w, r)
	})
}
