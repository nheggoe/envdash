package middleware

import (
	"envdash/internal/response"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("recover middleware invoked")
		defer func() {
			if err := recover(); err != nil {
				response.WriteError(w, http.StatusInternalServerError)
				slog.Error("recovered from panic",
					"request", fmt.Sprintf("%s %s", r.Method, r.URL),
					"err", err,
				)
				log.Println(string(debug.Stack()))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
