package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/config"
	"net/http"
)

type Service interface {
	// Status returns the service status code, according to the specification, return
	// 200 if everything is ok, 500 otherwise
	Status(ctx context.Context) int
}

type Services struct {
	Country CountryService
	// Meteo
	// OpenAQ
	// Nominatim
	// Currency
	// Notification
	Health HealthService
}

func InitServices(cfg config.ServiceConfig) Services {
	httpClient := &http.Client{
		Timeout: client.DefaultTimeOut,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 10, //nolint:mnd
		},
	}
	country := BuildCountryService(cfg.CountryAPI, httpClient)
	health := BuildHealthService(country)
	return Services{
		Country: country,
		Health:  health,
	}
}

func BuildHealthService(country Service) HealthService {
	return HealthImpl{
		Country: country,
	}
}

func BuildCountryService(api string, httpClient *http.Client) CountryService {
	return CountryImpl{
		Client: client.NewCountriesClient(api, httpClient),
	}
}
