package service

import (
	"context"
	"envdash/internal/util"
	"errors"
	"fmt"
	"time"

	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repo"
)

// ErrInvalidCoordinates is returned when country coordinates are missing or invalid
var ErrInvalidCoordinates = errors.New("invalid country coordinates")

// Constants for validation, caching, and AQI thresholds
const (
	minCoordinates = 2
	cacheTTL       = 2 * time.Hour

	aqiGoodMax          = 12.0
	aqiModerateMax      = 35.4
	aqiSensitiveMax     = 55.4
	aqiUnhealthyMax     = 150.4
	aqiVeryUnhealthyMax = 250.4
)

// DashboardService defines the dashboard retrieval interface
type DashboardService interface {
	GetDashboard(ctx context.Context, id string) (model.Dashboard, error)
}

// dashboardService acts as the orchestrator for building dashboards
// It coordinates:
// - registration repo (config)
// - external API clients
// - cache (Firestore)
// - notifier (webhooks)
type dashboardService struct {
	regRepo        repo.RegistrationRepo
	countryClient  client.CountryClient
	meteoClient    client.MeteoClient
	openAQClient   client.OpenAQClient
	currencyClient client.CurrencyClient
	cache          repo.CacheRepo
	notifier       Notifier
}

// NewDashboardService initializes a new dashboard service with all dependencies
func NewDashboardService(
	regRepo repo.RegistrationRepo,
	countryClient client.CountryClient,
	meteoClient client.MeteoClient,
	openAQClient client.OpenAQClient,
	currencyClient client.CurrencyClient,
	cache repo.CacheRepo,
	notifier Notifier,
) DashboardService {
	return &dashboardService{
		regRepo:        regRepo,
		countryClient:  countryClient,
		meteoClient:    meteoClient,
		openAQClient:   openAQClient,
		currencyClient: currencyClient,
		cache:          cache,
		notifier:       notifier,
	}
}

// GetDashboard builds a dashboard from stored config and external data
func (s *dashboardService) GetDashboard(ctx context.Context, id string) (model.Dashboard, error) {

	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get registration: %w", err)
	}

	// Fetch country data (cached since it's reused a lot)
	var country model.Country
	key := "country:" + reg.IsoCode

	if data, ok := s.cache.GetCache(ctx, key); ok {
		country = data.(model.Country)
	} else {
		country, err = s.countryClient.GetByCode(ctx, reg.IsoCode)
		if err != nil {
			return model.Dashboard{}, err
		}
		_ = s.cache.SetCache(ctx, key, country, cacheTTL)
	}

	// Ensure we have valid coordinates before using them
	if len(country.LatLng) < minCoordinates {
		return model.Dashboard{}, ErrInvalidCoordinates
	}

	lat := country.LatLng[0]
	lon := country.LatLng[1]

	timeStamp := time.Now()

	// Initialize response
	dashboard := model.Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		Features:      model.DashboardFeature{},
		LastRetrieval: util.FormatTime(timeStamp),
	}

	// Populate dashboard fields step by step
	s.populateCountryData(&dashboard, reg, country, lat, lon)
	s.populateWeather(ctx, &dashboard, reg, lat, lon)
	s.populateAirQuality(ctx, &dashboard, reg, lat, lon)
	s.populateCurrency(ctx, &dashboard, reg, country)

	// Trigger threshold events before invoke
	s.notifier.CheckThresholds(ctx, reg.IsoCode, dashboard.Features)

	// Always trigger INVOKE event
	s.notifier.Notify(ctx, model.EventInvoke, reg.IsoCode, timeStamp)

	return dashboard, nil
}

// populateCountryData fills static country fields
func (s *dashboardService) populateCountryData(
	d *model.Dashboard,
	reg model.Registration,
	country model.Country,
	lat, lon float64,
) {
	if reg.Features.Capital && len(country.Capital) > 0 {
		d.Features.Capital = new(country.Capital[0])
	}

	if reg.Features.Population {
		d.Features.Population = new(country.Population)
	}

	if reg.Features.Area {
		d.Features.Area = new(country.Area)
	}

	if reg.Features.Coordinates {
		d.Features.Coordinates = &model.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}
}

// populateWeather fetches and averages forecast data (cached)
func (s *dashboardService) populateWeather(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
	lat, lon float64,
) {
	if !reg.Features.Temperature && !reg.Features.Precipitation {
		return
	}

	key := fmt.Sprintf("meteo:%f:%f", lat, lon)

	var temps, precs []float64

	if data, ok := s.cache.GetCache(ctx, key); ok {
		cached := data.(map[string][]float64)
		temps = cached["temps"]
		precs = cached["precs"]
	} else {
		var err error
		temps, precs, err = s.meteoClient.GetForecast(ctx, lat, lon)
		if err != nil {
			return
		}
		_ = s.cache.SetCache(ctx, key, map[string][]float64{
			"temps": temps,
			"precs": precs,
		}, cacheTTL)
	}

	if reg.Features.Temperature && len(temps) > 0 {
		d.Features.Temperature = new(mean(temps))
	}

	if reg.Features.Precipitation && len(precs) > 0 {
		d.Features.Precipitation = new(mean(precs))
	}
}

// populateAirQuality fetches AQ data and computes AQI level
func (s *dashboardService) populateAirQuality(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
	lat, lon float64,
) {
	if !reg.Features.AirQuality {
		return
	}

	key := fmt.Sprintf("aq:%f:%f", lat, lon)

	var pm25, pm10 float64

	if data, ok := s.cache.GetCache(ctx, key); ok {
		cached := data.(map[string]float64)
		pm25 = cached["pm25"]
		pm10 = cached["pm10"]
	} else {
		var err error
		pm25, pm10, err = s.openAQClient.GetAirQuality(ctx, lat, lon)
		if err != nil {
			// fallback when API fails
			pm25, pm10 = -1, -1
		}
		_ = s.cache.SetCache(ctx, key, map[string]float64{
			"pm25": pm25,
			"pm10": pm10,
		}, cacheTTL)
	}

	level := "unknown"
	if pm25 >= 0 {
		level = computeAQILevel(pm25)
	}

	d.Features.AirQuality = &model.AirQuality{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}
}

// populateCurrency converts base currency to requested targets (cached)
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

	key := "currency:" + base

	var rates map[string]float64

	if data, ok := s.cache.GetCache(ctx, key); ok {
		rates = data.(map[string]float64)
	} else {
		resp, err := s.currencyClient.GetRates(ctx, base, reg.Features.TargetCurrencies...)
		if err != nil {
			return
		}
		rates = resp.Rates
		_ = s.cache.SetCache(ctx, key, rates, cacheTTL)
	}

	d.Features.TargetCurrencies = rates
}

// mean computes average of values
func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// computeAQILevel maps PM2.5 to AQI category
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
