package service

import (
	"context"
	"envdash/internal/model"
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
}

// NewHealthService initializes a [HealthService] with the provided [StatusChecker] dependencies for various components.
func NewHealthService(countryApi, meteoApi, openAQApi, nominatimApi, currencyApi, notificationService StatusChecker) HealthService {
	return HealthImpl{
		Country:      countryApi,
		Meteo:        meteoApi,
		OpenAQ:       openAQApi,
		Nominatim:    nominatimApi,
		Currency:     currencyApi,
		Notification: notificationService,
	}
}

// ServiceHealth aggregates the health status of various services and returns a consolidated ServiceHealth structure.
func (s HealthImpl) ServiceHealth(ctx context.Context) model.ServiceHealth {
	return model.ServiceHealth{
		CountriesStatus: s.Country.Status(ctx),
		MeteoStatus:     s.Meteo.Status(ctx),
		OpenAQStatus:    s.OpenAQ.Status(ctx),
		NominatimStatus: s.Nominatim.Status(ctx),
		CurrencyStatus:  s.Currency.Status(ctx),
		// NotificationStatus: s.Notification.Status(ctx), // TODO: uncomment when notification service is implemented
		Version: "v1",
		Uptime:  time.Duration(time.Since(startTime).Seconds()),
	}
}
