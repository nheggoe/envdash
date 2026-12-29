package middleware

import (
	"envdash/internal/response"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				response.WriteError(w, http.StatusInternalServerError)
				slog.Error("recovered from panic",
					slog.String("method", r.Method),
					slog.String("path", logPath(r.URL.Path)),
					slog.String("request_id", RequestID(r)),
					slog.Any("err", err),
					slog.String("stack", string(debug.Stack())),
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
