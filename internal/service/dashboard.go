package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"envdash/internal/client"
	"envdash/internal/model"
)

var ErrInvalidCoordinates = errors.New("invalid country coordinates")

const (
	minCoordinates      = 2
	aqiGoodMax          = 12.0
	aqiModerateMax      = 35.4
	aqiSensitiveMax     = 55.4
	aqiUnhealthyMax     = 150.4
	aqiVeryUnhealthyMax = 250.4
)

// DashboardService exposes dashboard retrieval functionality.
type DashboardService interface {
	GetDashboard(ctx context.Context, id string) (model.Dashboard, error)
}

// dashboardService coordinates all external clients and the registration repo.
type dashboardService struct {
	regRepo        RegistrationRepo
	countryClient  client.CountryClient
	meteoClient    client.MeteoClient
	openAQClient   client.OpenAQClient
	currencyClient client.CurrencyClient
}

// NewDashboardService wires dependencies into the service.
func NewDashboardService(
	regRepo RegistrationRepo,
	countryClient client.CountryClient,
	meteoClient client.MeteoClient,
	openAQClient client.OpenAQClient,
	currencyClient client.CurrencyClient,
) DashboardService {
	return &dashboardService{
		regRepo:        regRepo,
		countryClient:  countryClient,
		meteoClient:    meteoClient,
		openAQClient:   openAQClient,
		currencyClient: currencyClient,
	}
}

// GetDashboard builds a dashboard by combining stored config and external API data.
func (s *dashboardService) GetDashboard(ctx context.Context, id string) (model.Dashboard, error) {

	// Load stored configuration
	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get registration: %w", err)
	}

	// Fetch country info (used for multiple features)
	country, err := s.countryClient.GetByCode(ctx, reg.IsoCode)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get country data: %w", err)
	}

	// Coordinates are required for several APIs
	if len(country.LatLng) < minCoordinates {
		return model.Dashboard{}, ErrInvalidCoordinates
	}

	lat := country.LatLng[0]
	lon := country.LatLng[1]

	// Initialize response
	dashboard := model.Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		Features:      model.DashboardFeature{},
		LastRetrieval: time.Now().Format(timeFormat),
	}

	// Capital (use first if multiple exist)
	if reg.Features.Capital && len(country.Capital) > 0 {
		capital := country.Capital[0]
		dashboard.Features.Capital = &capital
	}

	// Population
	if reg.Features.Population {
		pop := country.Population
		dashboard.Features.Population = &pop
	}

	// Area
	if reg.Features.Area {
		area := country.Area
		dashboard.Features.Area = &area
	}

	// Coordinates
	if reg.Features.Coordinates {
		dashboard.Features.Coordinates = &model.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}

	// Weather data (temperature and precipitation)
	if reg.Features.Temperature || reg.Features.Precipitation {
		temps, precs, err := s.meteoClient.GetForecast(ctx, lat, lon)

		// If the API fails skips these values
		if err == nil {
			if reg.Features.Temperature && len(temps) > 0 {
				avgTemp := mean(temps)
				dashboard.Features.Temperature = &avgTemp
			}

			if reg.Features.Precipitation && len(precs) > 0 {
				avgPrec := mean(precs)
				dashboard.Features.Precipitation = &avgPrec
			}
		}
	}

	// Air quality data
	if reg.Features.AirQuality {
		pm25, pm10, err := s.openAQClient.GetAirQuality(ctx, lat, lon)

		level := "unknown"
		if err == nil && pm25 >= 0 {
			level = computeAQILevel(pm25)
		}

		dashboard.Features.AirQuality = &model.AirQuality{
			PM25:  pm25,
			PM10:  pm10,
			Level: level,
		}
	}

	// Currency conversion
	if len(reg.Features.TargetCurrencies) > 0 && len(country.Currencies) > 0 {

		// Extract base currency from the map
		var base string
		for code := range country.Currencies {
			base = code
			break
		}

		if base != "" {
			rates, err := s.currencyClient.GetRates(ctx, base, reg.Features.TargetCurrencies...)
			if err == nil {
				dashboard.Features.TargetCurrencies = rates.Rates
			}
		}
	}

	return dashboard, nil
}

// mean calculates the average of a slice of numbers.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	var sum float64
	for _, v := range values {
		sum += v
	}

	return sum / float64(len(values))
}

// computeAQILevel returns a simple AQI category based on PM2.5.
func computeAQILevel(pm25 float64) string {
	switch {
	case pm25 <= aqiGoodMax:
		return "Good"
	case pm25 <= aqiModerateMax:
		return "Moderate"
	case pm25 <= aqiSensitiveMax:
		return "Unhealthy for Sensitive Groups"
	case pm25 <= aqiUnhealthyMax:
		return "Unhealthy"
	case pm25 <= aqiVeryUnhealthyMax:
		return "Very Unhealthy"
	default:
		return "Hazardous"
	}
}
