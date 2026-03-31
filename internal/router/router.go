package router

import (
	"envdash/internal/config"
	"envdash/internal/handler"
	"envdash/internal/service"
	"fmt"
	"net/http"
)

func New(cfg config.RouterConfig, services service.Services) http.Handler {
	mux := http.NewServeMux()

	mux.Handle(fmt.Sprintf("%s/status/", cfg.Prefix),
		handler.NewStatusHandler(cfg.Prefix, services.Health),
	)

	mux.Handle(fmt.Sprintf("%s/registrations/", cfg.Prefix),
		handler.NewRegistrationHandler(cfg.Prefix, services.Registration, services.Notification),
	)

	mux.Handle(fmt.Sprintf("%s/dashboards/", cfg.Prefix),
		handler.NewDashboardHandler(cfg.Prefix, services.Dashboard),
	)

	return mux
}
