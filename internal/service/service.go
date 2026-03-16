package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/config"
	"net/http"
)

const maxIdleConnsPerHost = 10

type Service interface {
	// Status returns the service status code, according to the specification,
	// return 200 if everything is ok, 500 otherwise
	Status(ctx context.Context) int
}

type Services struct {
	Country  CountryService
	Currency CurrencyService
	// Meteo
	// OpenAQ
	// Nominatim
	// Notification
	Health HealthService
}

func InitServices(cfg config.ServiceConfig) Services {

	httpClient := &http.Client{
		Timeout: client.DefaultTimeOut,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: maxIdleConnsPerHost,
		},
	}

	country := BuildCountryService(cfg.CountryAPI, httpClient)
	currency := BuildCurrencyService(cfg.CurrencyAPI)

	health := BuildHealthService(country, currency)

	return Services{
		Country:  country,
		Currency: currency,
		Health:   health,
	}
}

func BuildHealthService(country Service, currency Service) HealthService {
	return HealthImpl{
		Country:  country,
		Currency: currency,
	}
}

func BuildCountryService(api string, httpClient *http.Client) CountryService {
	return CountryImpl{
		Client: client.NewCountriesClient(api, httpClient),
	}
}

func BuildCurrencyService(api string) CurrencyService {
	return CurrencyImpl{
		Client: client.NewCurrencyClient(api),
	}
}
