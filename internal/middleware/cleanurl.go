package middleware

import (
	"log/slog"
	"net/http"
	"strings"
)

// CleanURL modifies the incoming request's URL path by trimming trailing slashes and passes it to the next handler.
func CleanURL(h http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		slog.Debug("clean middleware invoked")
		path := request.URL.Path
		request.URL.Path = strings.TrimRight(path, "/")
		h.ServeHTTP(writer, request)
	})
}
