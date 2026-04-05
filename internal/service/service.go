package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/firestore"
)

// Services aggregates all application services
type Services struct {
	Authentication AuthenticationService
	Health         HealthService
	Registration   RegistrationService
	Notification   NotificationService
	Dashboard      DashboardService
}

// InitServices initializes and returns all services required by the application using the provided configuration.
func InitServices(cfg config.ServiceConfig, fs *firestore.Firestore) Services {
	rawCountryClient := client.NewCountriesClient(cfg.CountryAPI)
	rawMeteoClient := client.NewMeteoClient(cfg.OpenMeteoAPI)
	rawOpenAQClient := client.NewOpenAQClient(cfg.OpenAQAPI, cfg.OpenAQAPIKey)
	rawNominatimClient := client.NewNominatimClient(cfg.NominatimAPI)
	rawCurrencyClient := client.NewCurrencyClient(cfg.CurrencyAPI)
	cache := firestore.NewCacheRepo(fs)

	countryClient := client.NewCachedCountryClient(rawCountryClient, cache)
	meteoClient := client.NewCachedMeteoClient(rawMeteoClient, cache)
	openAQClient := client.NewCachedOpenAQClient(rawOpenAQClient, cache)
	currencyClient := client.NewCachedCurrencyClient(rawCurrencyClient, cache)

	notificationService := NewNotificationService(firestore.NewNotificationRepo(fs))
	registrationRepo := firestore.NewRegistrationRepo(fs)
	registrationService := NewRegistrationService(registrationRepo, notificationService, countryClient, currencyClient)

	newDashboardService := NewDashboardService(
		registrationRepo,
		countryClient,
		meteoClient,
		openAQClient,
		currencyClient,
		notificationService,
	)

	healthService := NewHealthService(
		rawCountryClient,
		rawMeteoClient,
		rawOpenAQClient,
		rawNominatimClient,
		rawCurrencyClient,
		fs,
		notificationService,
	)

	authService := NewAuthService(firestore.NewAuthRepo(fs))

	return Services{
		Authentication: authService,
		Health:         healthService,
		Registration:   registrationService,
		Notification:   notificationService,
		Dashboard:      newDashboardService,
	}
}
