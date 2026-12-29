package service

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/util"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"
)

// ==================== Interface ====================
var startTime = time.Now()

// HealthService defines methods for obtaining the health status of various
// services in the system.
type HealthService interface {
	ServiceHealth(ctx context.Context) model.ServiceHealth
	ProbeUpstream(ctx context.Context)
}

// StatusChecker defines an interface for checking and retrieving the status of
// a service.
type StatusChecker interface {
	// Status returns the dependency status exposed in the /status/ payload.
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
	check := util.MustNotNil("health service")
	check("country api", countryApi)
	check("meteo api", meteoApi)
	check("OpenAQ api", openAQApi)
	check("nominatim api", nominatimApi)
	check("currency api", currencyApi)
	check("notification DB", notificationDB)
	check("webhook counter", webhooks)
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
	h := model.ServiceHealth{
		Version: "v1",
		Uptime:  time.Duration(time.Since(startTime).Seconds()),
	}

	// health check to all services happens concurrently

	g, gCtx := errgroup.WithContext(ctx)

	set := func(dst *int, fn func(context.Context) int) {
		g.Go(func() error { *dst = fn(gCtx); return nil })
	}

	set(&h.CountriesStatus, s.Country.Status)
	set(&h.MeteoStatus, s.Meteo.Status)
	set(&h.OpenAQStatus, s.OpenAQ.Status)
	set(&h.NominatimStatus, s.Nominatim.Status)
	set(&h.CurrencyStatus, s.Currency.Status)
	set(&h.NotificationStatus, s.Notification.Status)
	g.Go(func() error { h.Webhooks = webhookCount(gCtx, s.Webhooks); return nil })

	_ = g.Wait() // all returns nil

	return h
}

// ProbeUpstream runs a health check against all upstream APIs and logs warnings
// for any that are unreachable. Intended to be called once at startup so
// misconfigurations surface immediately in the logs.
func (s HealthImpl) ProbeUpstream(ctx context.Context) {
	h := s.ServiceHealth(ctx)
	for name, status := range map[string]int{
		"countries_api":   h.CountriesStatus,
		"meteo_api":       h.MeteoStatus,
		"openaq_api":      h.OpenAQStatus,
		"nominatim_api":   h.NominatimStatus,
		"currency_api":    h.CurrencyStatus,
		"notification_db": h.NotificationStatus,
	} {
		if status != http.StatusOK {
			slog.Warn("upstream dependency unhealthy at startup",
				slog.String("service", name),
				slog.Int("status", status),
			)
		}
	}
}

// webhookCount returns the total webhook count, logging and returning 0 on error.
func webhookCount(ctx context.Context, wc WebhookCounter) int {
	count, err := wc.CountWebhooks(ctx)
	if err != nil {
		slog.Error("failed to count webhooks", slog.Any("err", err))
		return 0
	}
	return count
}
