package service

import (
	"envdash/internal/model"
	"time"
)

var startTime = time.Now()

type HealthService interface {
	ServiceHealth() model.ServiceHealth
}

type HealthImpl struct {
	Country      Service
	Meteo        Service
	OpenAQ       Service
	Nominatim    Service
	Currency     Service
	Notification Service
}

func (s HealthImpl) ServiceHealth() model.ServiceHealth {
	return model.ServiceHealth{
		CountriesStatus: s.Country.Status(),
		Version:         "v1",
		Uptime:          time.Duration(time.Since(startTime).Seconds()),
	}
}
