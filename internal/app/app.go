// Package app connects the feature services to their shared infrastructure.
package app

import (
	"envdash/internal/auth"
	"envdash/internal/cache"
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/dashboard"
	"envdash/internal/health"
	"envdash/internal/notification"
	"envdash/internal/registration"
	"envdash/internal/store"
)

type App struct {
	Health        *health.Service
	Cache         cache.Repository
	auth          *auth.Service
	registrations *registration.Service
	notifications *notification.Service
	dashboards    *dashboard.Service
}

func New(cfg config.ClientConfig, db *store.DB) *App {
	cacheRepo := cache.NewFirestoreRepository(db.Client)
	registrations := registration.NewFirestoreRepository(db.Client)
	notifications := notification.NewService(notification.NewFirestoreRepository(db.Client))

	// Health checks use the upstream clients directly, bypassing the cache.
	countries := client.NewCountriesClient(cfg.CountryAPIURL)
	meteo := client.NewMeteoClient(cfg.OpenMeteoAPIURL)
	openAQ := client.NewOpenAQClient(cfg.OpenAQAPIURL, cfg.OpenAQAPIKey)
	nominatim := client.NewNominatimClient(cfg.NominatimAPIURL)
	currency := client.NewCurrencyClient(cfg.CurrencyAPIURL)

	cachedCountries := client.NewCachedCountryClient(countries, cacheRepo)
	cachedCurrency := client.NewCachedCurrencyClient(currency, cacheRepo)
	return &App{
		Health:        health.NewService(countries, meteo, openAQ, nominatim, currency, db, notifications),
		Cache:         cacheRepo,
		auth:          auth.NewService(auth.NewFirestoreRepository(db.Client)),
		registrations: registration.NewService(registrations, notifications, cachedCountries, cachedCurrency),
		notifications: notifications,
		dashboards: dashboard.NewService(
			registrations,
			cachedCountries,
			client.NewCachedMeteoClient(meteo, cacheRepo),
			client.NewCachedOpenAQClient(openAQ, cacheRepo),
			client.NewCachedNominatimClient(nominatim, cacheRepo),
			cachedCurrency,
			notifications,
		),
	}
}
