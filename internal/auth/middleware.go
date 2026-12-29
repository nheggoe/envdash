package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"envdash/internal/config"
	"envdash/internal/httpx"
)

// Authenticator checks the API key on a protected request.
type Authenticator interface {
	Authenticate(ctx context.Context, apiKey string) error
}

func Middleware(svc Authenticator, cfg config.RouterConfig, publicPaths ...string) func(http.Handler) http.Handler {
	allowed := buildAllowedPaths(cfg.Prefix, publicPaths)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublicPath(r.URL.EscapedPath(), allowed) {
				next.ServeHTTP(w, r)
				return
			}

			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				writeUnauthorized(w)
				return
			}

			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second) //nolint:mnd
			defer cancel()

			if err := svc.Authenticate(ctx, apiKey); err != nil {
				if errors.Is(err, ErrInvalidKey) {
					writeUnauthorized(w, "invalid api key")
					return
				}
				slog.Error("authentication check failed", slog.Any("err", err))
				httpx.WriteError(w, http.StatusInternalServerError)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeUnauthorized(w http.ResponseWriter, message ...string) {
	w.Header().Set("WWW-Authenticate", `ApiKey realm="envdash"`)
	httpx.WriteError(w, http.StatusUnauthorized, message...)
}

func buildAllowedPaths(prefix string, paths []string) []string {
	allowed := make([]string, 0, len(paths))
	for _, path := range paths {
		result, err := url.JoinPath(prefix, path)
		if err != nil {
			slog.Warn("invalid public path",
				slog.String("path", path),
				slog.Any("err", err),
			)
			continue
		}
		allowed = append(allowed, normalizePath(result))
	}
	return allowed
}

func isPublicPath(requestPath string, allowed []string) bool {
	cleaned := normalizePath(requestPath)
	for _, path := range allowed {
		if strings.HasPrefix(cleaned, path) {
			return true
		}
	}
	return false
}

func normalizePath(path string) string {
	return strings.Trim(path, "/")
}
