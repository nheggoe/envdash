package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// Logging wraps an HTTP handler to log request details,
// including method, path, status, duration, and metadata.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			reqID := RequestID(r)
			rw := &responseWriter{ResponseWriter: w}

			slog.Info(
				"request received",
				"method", r.Method,
				"path", r.URL.Path,
				"request_id", reqID,
				"remote_addr", r.RemoteAddr,
				"user_agent", r.UserAgent(),
			)

			next.ServeHTTP(rw, r)

			status := rw.status
			if status == 0 {
				slog.Warn("no handler wrote a response", "method", r.Method, "path", r.URL.Path)
				status = http.StatusOK
			}

			slog.Info(
				"request completed",
				"request_id", reqID,
				"status", status,
				"duration_ms", time.Since(start).Milliseconds(),
				"bytes", rw.bytes,
			)
		},
	)
}

type responseWriter struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(p)
	rw.bytes += n
	return n, err
}
