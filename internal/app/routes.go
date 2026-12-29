package app

import (
	"log/slog"
	"net/http"

	"envdash/internal/auth"
	"envdash/internal/config"
	"envdash/internal/dashboard"
	"envdash/internal/health"
	"envdash/internal/middleware"
	"envdash/internal/notification"
	"envdash/internal/registration"
	"envdash/internal/spec"
)

// Handler applies the production middleware to the feature routes.
func (a *App) Handler(cfg config.RouterConfig) http.Handler {
	chain := middleware.Chain(
		middleware.JSONNotFound,
		middleware.SetRequestID,
		middleware.Logging,
		middleware.AppendSlash,
		auth.Middleware(a.auth, cfg, auth.Endpoint, health.Endpoint, spec.Endpoint),
		middleware.Recover,
	)
	return chain(a.routes(cfg))
}

func (a *App) routes(cfg config.RouterConfig) http.Handler {
	mux := http.NewServeMux()
	prefix := cfg.Prefix
	register := func(endpoint string, handler http.Handler) {
		mux.Handle(prefix+endpoint+"/", handler)
	}
	register(auth.Endpoint, auth.NewHandler(prefix, a.auth))
	register(health.Endpoint, health.NewHandler(prefix, a.Health))
	register(registration.Endpoint, registration.NewHandler(prefix, a.registrations))
	register(dashboard.Endpoint, dashboard.NewHandler(prefix, a.dashboards))
	register(notification.Endpoint, notification.NewHandler(prefix, a.notifications))
	register(spec.Endpoint, spec.NewHandler(prefix, cfg.BaseURL))
	slog.Info("router initialized", slog.String("prefix", prefix))
	return mux
}
