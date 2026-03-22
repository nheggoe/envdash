package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/tmpdb"
)

type Services struct {
	// Notification
	Health       HealthService
	Registration RegistrationService
}

func InitServices(cfg config.ServiceConfig) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)
	// notificatonService

	health := NewHealthService(
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		nil, // FIXME: replace it with the actual notification service
	)

	registration := NewRegistrationService(tmpdb.NewInMemoryRegistrationRepo()) // FIXME: replace it with actual DB when it is implemented

	return Services{
		Health:       health,
		Registration: registration,
	}
}
