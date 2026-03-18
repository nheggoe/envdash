package service

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repository"
	"net/http"
	"time"
)

var startTime = time.Now()

type HealthService interface {
	ServiceHealth(ctx context.Context) model.ServiceHealth
}

type HealthImpl struct {
	Country          Service
	Meteo            Service
	OpenAQ           Service
	Nominatim        Service
	Currency         Service
	Notification     Service
	NotificationRepo *repository.FirestoreRepository
}

func (s HealthImpl) ServiceHealth(ctx context.Context) model.ServiceHealth {
	dbStatus := http.StatusOK
	if err := s.NotificationRepo.Ping(ctx); err != nil {
		dbStatus = http.StatusInternalServerError
	}
	return model.ServiceHealth{
		CountriesStatus:    s.Country.Status(ctx),
		CurrencyStatus:     s.Currency.Status(ctx),
		MeteoStatus:        s.Meteo.Status(ctx),
		NotificationStatus: dbStatus,
		Version:            "v1",
		Uptime:             time.Duration(time.Since(startTime).Seconds()),
	}
}
