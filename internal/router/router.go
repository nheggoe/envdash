package router

import (
	"envdash/internal/config"
	"envdash/internal/handler"
	"envdash/internal/service"
	"log/slog"
	"net/http"
)

func New(cfg config.RouterConfig, services service.Services) http.Handler {
	mux := http.NewServeMux()
	prefix := cfg.Prefix

	register := registerHelper(mux, prefix)
	register(handler.EndpointAuth, handler.NewAuthenticationHandler(prefix, services.Authentication))
	register(handler.EndpointStatus, handler.NewStatusHandler(prefix, services.Health))
	register(handler.EndpointRegistration, handler.NewRegistrationHandler(prefix, services.Registration))
	register(handler.EndpointDashboard, handler.NewDashboardHandler(prefix, services.Dashboard))
	register(handler.EndpointNotification, handler.NewNotificationHandler(prefix, services.Notification))
	register(handler.EndpointSpec, handler.NewSpecHandler(prefix, cfg.BaseURL))

	slog.Info("router initialized", slog.String("prefix", prefix))

	return mux
}

// registerHelper returns a function to register handlers with endpoints
// prefixed by the given path prefix.
func registerHelper(mux *http.ServeMux, pfx string) func(endpoint string, handler http.Handler) {
	return func(endpoint string, handler http.Handler) {
		mux.Handle(pfx+endpoint+"/", handler)
	}
}
