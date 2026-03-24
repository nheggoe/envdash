package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/repository"
	"fmt"
	// "log"
)

// Services aggregates all application services, exposing them for use by other components.
type Services struct {
	Health       HealthService
	Registration RegistrationService
	Notification NotificationService
}

// InitServices initializes and returns all services required by the application using the provided configuration.
func InitServices(ctx context.Context, cfg config.ServiceConfig) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)

	// notificatonService := ...

	repo, err := repository.NewFirestoreRepository(ctx, cfg.FirebaseProjectID)
	if err != nil {
		panic(fmt.Sprintf("failed to init firestore: %v", err))
	}

	health := NewHealthService(
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		repo,
	)

	registration := NewRegistrationService(repo, repo)

	return Services{
		Health:       health,
		Registration: registration,
	}
}
