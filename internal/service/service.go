package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/firestore"
)

// Services aggregates all application services
type Services struct {
	Health       HealthService
	Registration RegistrationService
	Notification NotificationService
	Dashboard    DashboardService
}

// InitServices initializes and returns all services required by the application using the provided configuration.
func InitServices(cfg config.ServiceConfig, fs *firestore.Firestore) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)

	notificationService := NewNotificationService(firestore.NewNotificationRepo(fs))
	registrationRepo := firestore.NewRegistrationRepo(fs)
	registration := NewRegistrationService(registrationRepo, notificationService, countryClient)
	cache := firestore.NewCacheRepo(fs)

	dashboard := NewDashboardService(
		registrationRepo,
		countryClient,
		meteoClient,
		openAQClient,
		currencyClient,
		cache,
		notificationService,
	)

	health := NewHealthService(
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		fs,
		notificationService,
	)

	return Services{
		Health:       health,
		Registration: registration,
		Notification: notificationService,
		Dashboard:    dashboard,
	}
}
