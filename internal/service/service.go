package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/repository"
)

// Services aggregates all application services
type Services struct {
	Health       HealthService
	Registration RegistrationService
	Notification NotificationService
	Dashboard    DashboardService
}

// InitServices initializes services using Firestore (correct version)
func InitServices(cfg config.ServiceConfig, fs *repository.Firestore) Services {
	countryClient := client.NewCountriesClient(cfg.CountryAPI)
	meteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	openAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	nominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	currencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)

	notificationService := NewNotificationService(repository.NewNotificationRepo(fs))
	registrationRepo := repository.NewRegistrationRepo(fs)
	registration := NewRegistrationService(registrationRepo)
	cache := repository.NewCacheRepo(fs)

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
