package middleware

import (
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// API key revocation puts the key in the path after /auth/.
func logPath(path string) string {
	if prefix, key, found := strings.Cut(path, "/auth/"); found && key != "" {
		return prefix + "/auth/[redacted]"
	}
	return path
}

// Logging wraps an HTTP handler to log request details,
// including method, path, status, duration, and metadata.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			reqID := RequestID(r)
			rw := &responseWriter{ResponseWriter: w}

			slog.Info("request received",
				slog.String("method", r.Method),
				slog.String("path", logPath(r.URL.Path)),
				slog.String("request_id", reqID),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
			)

			next.ServeHTTP(rw, r)

			status := rw.status
			if status == 0 {
				slog.Warn("no handler wrote a response",
					slog.String("method", r.Method),
					slog.String("path", logPath(r.URL.Path)),
				)
				status = http.StatusOK
			}

			slog.Info("request completed",
				slog.String("request_id", reqID),
				slog.Int("status", status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
				slog.Int("bytes", rw.bytes),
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
