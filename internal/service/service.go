package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
)

const maxIdleConnsPerHost = 10

type Services struct {
	// Notification
	Health HealthService
}

func InitServices(cfg config.ServiceConfig) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)
	// notificatonServic

	health := NewHealthService(
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		nil,
	)

	return Services{
		Health: health,
	}
}
