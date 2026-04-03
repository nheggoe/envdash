package middleware

import (
	"envdash/internal/response"
	"net/http"
)

var _ MiddleWare = JSONNotFound

// JSONNotFound overrides the default go plaintext http.Server 404 not found with JSON structure
func JSONNotFound(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nfw := &notFoundWriter{ResponseWriter: w}
		next.ServeHTTP(nfw, r)
		if nfw.intercepted {
			response.WriteError(w, http.StatusNotFound)
		}
	})
}

type notFoundWriter struct {
	http.ResponseWriter
	intercepted bool
}

func (w *notFoundWriter) WriteHeader(code int) {
	if code == http.StatusNotFound && w.Header().Get("Content-Type") != "application/json" {
		w.intercepted = true
		return // suppress Go's default plain-text 404
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *notFoundWriter) Write(b []byte) (int, error) {
	if w.intercepted {
		return len(b), nil // discard default body
	}
	return w.ResponseWriter.Write(b)
}
