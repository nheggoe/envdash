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

func (s *dashboardService) GetDashboard(ctx context.Context, id string) (model.Dashboard, error) {

	// Load stored configuration
	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get registration: %w", err)
	}

	// Fetch country info once, reused for multiple features
	country, err := s.countryClient.GetByCode(ctx, reg.IsoCode)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get country data: %w", err)
	}

	// Make sure we have valid coordinates before using them
	if len(country.LatLng) < minCoordinates {
		return model.Dashboard{}, ErrInvalidCoordinates
	}

	lat := country.LatLng[0]
	lon := country.LatLng[1]

	// Initialize the response object
	dashboard := model.Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		Features:      model.DashboardFeature{},
		LastRetrieval: time.Now().Format(timeFormat),
	}

	// Populate different parts of the dashboard
	s.populateCountryData(&dashboard, reg, country, lat, lon)
	s.populateWeather(ctx, &dashboard, reg, lat, lon)
	s.populateAirQuality(ctx, &dashboard, reg, lat, lon)
	s.populateCurrency(ctx, &dashboard, reg, country)

	return dashboard, nil
}

// populateCountryData fills in static country-related fields
func (s *dashboardService) populateCountryData(
	d *model.Dashboard,
	reg model.Registration,
	country model.Country,
	lat, lon float64,
) {
	if reg.Features.Capital && len(country.Capital) > 0 {
		capital := country.Capital[0]
		d.Features.Capital = &capital
	}

	// Population
	if reg.Features.Population {
		pop := country.Population
		d.Features.Population = &pop
	}

	// Area
	if reg.Features.Area {
		area := country.Area
		d.Features.Area = &area
	}

	// Coordinates (country centroid)
	if reg.Features.Coordinates {
		d.Features.Coordinates = &model.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}
}

// populateWeather fetches and aggregates temperature and precipitation
func (s *dashboardService) populateWeather(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
	lat, lon float64,
) {
	if !reg.Features.Temperature && !reg.Features.Precipitation {
		return
	}

	temps, precs, err := s.meteoClient.GetForecast(ctx, lat, lon)
	if err != nil {
		return
	}

	// Compute average temperature
	if reg.Features.Temperature && len(temps) > 0 {
		avgTemp := mean(temps)
		d.Features.Temperature = &avgTemp
	}

	// Compute average precipitation
	if reg.Features.Precipitation && len(precs) > 0 {
		avgPrec := mean(precs)
		d.Features.Precipitation = &avgPrec
	}
}

// populateAirQuality fetches air quality and derives AQI level
func (s *dashboardService) populateAirQuality(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
	lat, lon float64,
) {
	if !reg.Features.AirQuality {
		return
	}

	pm25, pm10, err := s.openAQClient.GetAirQuality(ctx, lat, lon)

	level := "unknown"
	if err == nil && pm25 >= 0 {
		level = computeAQILevel(pm25)
	}

	d.Features.AirQuality = &model.AirQuality{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}
}

// populateCurrency converts base currency into requested target currencies
func (s *dashboardService) populateCurrency(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
	country model.Country,
) {
	if len(reg.Features.TargetCurrencies) == 0 || len(country.Currencies) == 0 {
		return
	}

	var base string
	for code := range country.Currencies {
		base = code
		break
	}

	if base == "" {
		return
	}

	rates, err := s.currencyClient.GetRates(ctx, base, reg.Features.TargetCurrencies...)
	if err != nil {
		return
	}

	d.Features.TargetCurrencies = rates.Rates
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
