package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/tmpdb"
	"envdash/internal/repository"
	"log/slog"
	"net/http"
)

// Services aggregates all application services, exposing them for use by other components.
type Services struct {
	// Notification
	Health       HealthService
	Registration RegistrationService
}

// InitServices initializes and returns all services required by the application using the provided configuration.
func InitServices(ctx context.Context, cfg config.ServiceConfig) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)

	// notificatonService := ...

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
