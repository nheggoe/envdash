package health

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"

	"envdash/internal/util"
)

var startTime = time.Now()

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

// Service checks upstream services and reports application health.
type Service struct {
	countries      StatusChecker
	meteo          StatusChecker
	openAQ         StatusChecker
	nominatim      StatusChecker
	currency       StatusChecker
	notificationDB StatusChecker
	webhooks       WebhookCounter
}

// NewService initializes a [Service] with the provided [StatusChecker] dependencies for various components.
func NewService(countryApi, meteoApi, openAQApi, nominatimApi, currencyApi StatusChecker, notificationDB Pinger, webhooks WebhookCounter) *Service {
	check := util.MustNotNil("health service")
	check("country api", countryApi)
	check("meteo api", meteoApi)
	check("OpenAQ api", openAQApi)
	check("nominatim api", nominatimApi)
	check("currency api", currencyApi)
	check("notification DB", notificationDB)
	check("webhook counter", webhooks)
	return &Service{
		countries:      countryApi,
		meteo:          meteoApi,
		openAQ:         openAQApi,
		nominatim:      nominatimApi,
		currency:       currencyApi,
		notificationDB: pingerAdapter{p: notificationDB},
		webhooks:       webhooks,
	}
}

// ServiceHealth aggregates the health status of various services and returns a consolidated Status structure.
func (s *Service) ServiceHealth(ctx context.Context) Status {
	h := Status{
		Version: "v1",
		Uptime:  int64(time.Since(startTime) / time.Second),
	}

	// health check to all services happens concurrently

	g, gCtx := errgroup.WithContext(ctx)

	set := func(dst *int, fn func(context.Context) int) {
		g.Go(func() error { *dst = fn(gCtx); return nil })
	}

	set(&h.CountriesStatus, s.countries.Status)
	set(&h.MeteoStatus, s.meteo.Status)
	set(&h.OpenAQStatus, s.openAQ.Status)
	set(&h.NominatimStatus, s.nominatim.Status)
	set(&h.CurrencyStatus, s.currency.Status)
	set(&h.NotificationStatus, s.notificationDB.Status)
	g.Go(func() error { h.Webhooks = webhookCount(gCtx, s.webhooks); return nil })

	_ = g.Wait() // all returns nil

	return h
}

// ProbeUpstream runs a health check against all upstream APIs and logs warnings
// for any that are unreachable. Intended to be called once at startup so
// misconfigurations surface immediately in the logs.
func (s *Service) ProbeUpstream(ctx context.Context) {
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
