package router

import (
	"envdash/internal/config"
	"envdash/internal/handler"
	"envdash/internal/service"
	"net/http"
)

func New(cfg config.RouterConfig, services service.Services) http.Handler {
	prefix := cfg.Prefix
	mux := http.NewServeMux()
	mux.Handle(prefix+handler.EndpointNotification+"/", handler.NewNotificationHandler(prefix, services.Notification))
	mux.Handle(prefix+handler.EndpointRegistration+"/", handler.NewRegistrationHandler(prefix, services.Registration))
	mux.Handle(prefix+handler.EndpointStatus+"/", handler.NewStatusHandler(prefix, services.Health))
	mux.Handle(prefix+handler.EndpointDashboard+"/", handler.NewDashboardHandler(cfg.Prefix, services.Dashboard))

	return mux
}
