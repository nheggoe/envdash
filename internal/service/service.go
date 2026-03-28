package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/firestore"
)

// Services aggregates all application services, exposing them for use by other components.
type Services struct {
	Health       HealthService
	Registration RegistrationService
	Notification NotificationService
}

// InitServices initializes and returns all services required by the application using the provided configuration.
func InitServices(cfg config.ServiceConfig, fs *firestore.Firestore) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)

	notificationService := NewNotificationService(firestore.NewNotificationRepo(fs))

	health := NewHealthService(
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		fs,
		notificationService,
	)

	registration := NewRegistrationService(firestore.NewRegistrationRepo(fs), notificationService, countryClient)

	return Services{
		Health:       health,
		Registration: registration,
		Notification: notificationService,
	}
}
