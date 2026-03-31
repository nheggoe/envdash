package service

import (
	"context"
	"envdash/internal/model"
	"log/slog"
	"net/http"
	"time"
)

// ==================== Interface ====================
var startTime = time.Now()

// HealthService defines methods for obtaining the health status of various
// services in the system.
type HealthService interface {
	ServiceHealth(ctx context.Context) model.ServiceHealth
}

// StatusChecker defines an interface for checking and retrieving the status of
// a service.
type StatusChecker interface {
	// Status returns the service status code, according to the specification,
	// return 200 if everything is ok, 500 otherwise
	Status(ctx context.Context) int
}

// Pinger checks connectivity to a backing service.
type Pinger interface {
	Ping(ctx context.Context) error
}

// pingerAdapter wraps a Pinger into a StatusChecker.
type pingerAdapter struct{ p Pinger }

func (a pingerAdapter) Status(ctx context.Context) int {
	if err := a.p.Ping(ctx); err != nil {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}

// WebhookCounter returns the total number of registered webhooks.
type WebhookCounter interface {
	CountWebhooks(ctx context.Context) (int, error)
}

//  ==================== Implementation ====================

// HealthImpl represents the implementation of the HealthService interface using
// multiple StatusChecker dependencies.
type HealthImpl struct {
	Country      StatusChecker
	Meteo        StatusChecker
	OpenAQ       StatusChecker
	Nominatim    StatusChecker
	Currency     StatusChecker
	Notification StatusChecker
	Webhooks     WebhookCounter
}

// NewHealthService initializes a [HealthService] with the provided [StatusChecker] dependencies for various components.
func NewHealthService(countryApi, meteoApi, openAQApi, nominatimApi, currencyApi StatusChecker, notificationDB Pinger, webhooks WebhookCounter) HealthService {
	return HealthImpl{
		Country:      countryApi,
		Meteo:        meteoApi,
		OpenAQ:       openAQApi,
		Nominatim:    nominatimApi,
		Currency:     currencyApi,
		Notification: pingerAdapter{p: notificationDB},
		Webhooks:     webhooks,
	}
}

// ServiceHealth aggregates the health status of various services and returns a consolidated ServiceHealth structure.
func (s HealthImpl) ServiceHealth(ctx context.Context) model.ServiceHealth {
	return model.ServiceHealth{
		CountriesStatus:    s.Country.Status(ctx),
		MeteoStatus:        s.Meteo.Status(ctx),
		OpenAQStatus:       s.OpenAQ.Status(ctx),
		NominatimStatus:    s.Nominatim.Status(ctx),
		CurrencyStatus:     s.Currency.Status(ctx),
		NotificationStatus: s.Notification.Status(ctx),
		Webhooks:           webhookCount(ctx, s.Webhooks),
		Version:            "v1",
		Uptime:             time.Duration(time.Since(startTime).Seconds()),
	}
}

// webhookCount returns the total webhook count, logging and returning 0 on error.
func webhookCount(ctx context.Context, wc WebhookCounter) int {
	count, err := wc.CountWebhooks(ctx)
	if err != nil {
		slog.Error("failed to count webhooks", "error", err)
		return 0
	}
	return count
}
