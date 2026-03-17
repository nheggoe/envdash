package service

import (
	"context"
	"envdash/internal/model"
	"time"
)

var startTime = time.Now()

type HealthService interface {
	ServiceHealth(ctx context.Context) model.ServiceHealth
}

type HealthImpl struct {
	Country      Service
	Meteo        Service
	OpenAQ       Service
	Nominatim    Service
	Currency     Service
	Notification Service
}

func (s HealthImpl) ServiceHealth(ctx context.Context) model.ServiceHealth {
	return model.ServiceHealth{
		CountriesStatus: s.Country.Status(ctx),
		CurrencyStatus:  s.Currency.Status(ctx),
		MeteoStatus:     s.Meteo.Status(ctx),
		Version:         "v1",
		Uptime:          time.Duration(time.Since(startTime).Seconds()),
	}
}
