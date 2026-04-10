package service

import (
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/repo"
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
func InitServices(cfg config.ClientConfig, repos repo.Repositories, db Pinger) Services {
	rawCountryClient := client.NewCountriesClient(cfg.CountryAPIURL)
	rawMeteoClient := client.NewMeteoClient(cfg.OpenMeteoAPIURL)
	rawOpenAQClient := client.NewOpenAQClient(cfg.OpenAQAPIURL, cfg.OpenAQAPIKey)
	rawNominatimClient := client.NewNominatimClient(cfg.NominatimAPIURL)
	rawCurrencyClient := client.NewCurrencyClient(cfg.CurrencyAPIURL)

	countryClient := client.NewCachedCountryClient(rawCountryClient, repos.Cache)
	meteoClient := client.NewCachedMeteoClient(rawMeteoClient, repos.Cache)
	openAQClient := client.NewCachedOpenAQClient(rawOpenAQClient, repos.Cache)
	nominatimClient := client.NewCachedNominatimClient(rawNominatimClient, repos.Cache)
	currencyClient := client.NewCachedCurrencyClient(rawCurrencyClient, repos.Cache)

	notificationService := NewNotificationService(repos.Notification)
	registrationService := NewRegistrationService(repos.Registration, notificationService, countryClient, currencyClient)

	dashboardService := NewDashboardService(
		repos.Registration,
		countryClient,
		meteoClient,
		openAQClient,
		nominatimClient,
		currencyClient,
		notificationService,
	)

	healthService := NewHealthService(
		rawCountryClient,
		rawMeteoClient,
		rawOpenAQClient,
		rawNominatimClient,
		rawCurrencyClient,
		db,
		notificationService,
	)

	authService := NewAuthService(repos.Auth)

	return Services{
		Authentication: authService,
		Health:         healthService,
		Registration:   registrationService,
		Notification:   notificationService,
		Dashboard:      dashboardService,
	}
}
