package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/repository"
	"log/slog"
	"net/http"
)

const maxIdleConnsPerHost = 10

type Service interface {
	// Status returns the service status code, according to the specification,
	// return 200 if everything is ok, 500 otherwise
	Status(ctx context.Context) int
}

type Services struct {
	Country  CountryService
	Currency CurrencyService
	Meteo    MeteoService
	// OpenAQ
	// Nominatim
	// Notification
	Repo   *repository.FirestoreRepository
	Health HealthService
}

func InitServices(ctx context.Context, cfg config.ServiceConfig) Services {

	httpClient := &http.Client{
		Timeout: client.DefaultTimeOut,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: maxIdleConnsPerHost,
		},
	}

	repo, err := repository.NewFirestoreRepository(ctx, cfg.FirebaseProjectID)
	if err != nil {
		slog.Error("Failed to initialize repo", "err", err)
		panic(err)
	}
	country := BuildCountryService(cfg.CountryAPI, httpClient)
	currency := BuildCurrencyService(cfg.CurrencyAPI)
	meteo := BuildMeteoService(cfg.OpenMeteoAPI)
	health := BuildHealthService(country, currency, meteo, repo)

	return Services{
		Country:  country,
		Currency: currency,
		Meteo:    meteo,
		Repo:     repo,
		Health:   health,
	}
}

func BuildHealthService(country Service, currency Service, meteo Service, repo *repository.FirestoreRepository) HealthService {
	return HealthImpl{
		Country:          country,
		Currency:         currency,
		Meteo:            meteo,
		NotificationRepo: repo,
	}
}

func BuildCountryService(api string, httpClient *http.Client) CountryService {
	return CountryImpl{
		Client: client.NewCountriesClient(api, httpClient),
	}
}

func BuildCurrencyService(api string) CurrencyService {
	return CurrencyImpl{
		Client: client.NewCurrencyClient(api),
	}
}

func BuildMeteoService(api string) MeteoService {
	return MeteoImpl{
		Client: client.NewMeteoClient(api),
	}
}
