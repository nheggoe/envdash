package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			err := recover()
			if err != nil {
				slog.Error("recovered from panic",
					"request", fmt.Sprintf("%s %s", r.Method, r.URL),
					"err", err,
				)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
