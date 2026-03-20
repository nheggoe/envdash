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
	Country   CountryService
	Currency  CurrencyService
	Meteo     MeteoService
	OpenAQ    OpenAQService
	Nominatim NominatimService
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
	meteo := BuildMeteoService(cfg.OpenMeteoAPI)
	openAQ := BuildOpenAQService(cfg.OpenAQAPI)
	nominatim := BuildNominatimService(cfg.NominatimAPI)
	health := BuildHealthService(country, currency, meteo, openAQ, nominatim)

	return Services{
		Country:   country,
		Currency:  currency,
		Meteo:     meteo,
		OpenAQ:    openAQ,
		Nominatim: nominatim,
		Health:    health,
	}
}

func BuildHealthService(country Service, currency Service, meteo Service, openAQ Service, nominatim Service) HealthService {
	return HealthImpl{
		Country:   country,
		Currency:  currency,
		Meteo:     meteo,
		OpenAQ:    openAQ,
		Nominatim: nominatim,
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

func BuildMeteoService(api string) MeteoService {
	return MeteoImpl{
		Client: client.NewMeteoClient(api),
	}
}

func BuildOpenAQService(api string) OpenAQService {
	return OpenAQImpl{
		Client: client.NewOpenAQClient(api),
	}
}

func BuildNominatimService(api string) NominatimService {
	return NominatimImpl{
		Client: client.NewNominatimClient(api),
	}
}
