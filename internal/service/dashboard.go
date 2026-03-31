package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repository"
)

var ErrInvalidCoordinates = errors.New("invalid country coordinates")

const (
	minCoordinates = 2
	cacheTTL       = 2 * time.Hour

	aqiGoodMax          = 12.0
	aqiModerateMax      = 35.4
	aqiSensitiveMax     = 55.4
	aqiUnhealthyMax     = 150.4
	aqiVeryUnhealthyMax = 250.4
)

type DashboardService interface {
	GetDashboard(ctx context.Context, id string) (model.Dashboard, error)
}

type dashboardService struct {
	regRepo        RegistrationRepo
	countryClient  client.CountryClient
	meteoClient    client.MeteoClient
	openAQClient   client.OpenAQClient
	currencyClient client.CurrencyClient
	cache          *repository.CacheRepo
}

func NewDashboardService(
	regRepo RegistrationRepo,
	countryClient client.CountryClient,
	meteoClient client.MeteoClient,
	openAQClient client.OpenAQClient,
	currencyClient client.CurrencyClient,
	cache *repository.CacheRepo,
) DashboardService {
	return &dashboardService{
		regRepo:        regRepo,
		countryClient:  countryClient,
		meteoClient:    meteoClient,
		openAQClient:   openAQClient,
		currencyClient: currencyClient,
		cache:          cache,
	}
}

func (s *dashboardService) GetDashboard(ctx context.Context, id string) (model.Dashboard, error) {

	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get registration: %w", err)
	}

	// --- COUNTRY (CACHED)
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

	if len(country.LatLng) < minCoordinates {
		return model.Dashboard{}, ErrInvalidCoordinates
	}

	lat := country.LatLng[0]
	lon := country.LatLng[1]

	dashboard := model.Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		Features:      model.DashboardFeature{},
		LastRetrieval: time.Now().Format(timeFormat),
	}

	s.populateCountryData(&dashboard, reg, country, lat, lon)
	s.populateWeather(ctx, &dashboard, reg, lat, lon)
	s.populateAirQuality(ctx, &dashboard, reg, lat, lon)
	s.populateCurrency(ctx, &dashboard, reg, country)

	return dashboard, nil
}

func (s *dashboardService) populateCountryData(
	d *model.Dashboard,
	reg model.Registration,
	country model.Country,
	lat, lon float64,
) {
	if reg.Features.Capital && len(country.Capital) > 0 {
		c := country.Capital[0]
		d.Features.Capital = &c
	}

	if reg.Features.Population {
		p := country.Population
		d.Features.Population = &p
	}

	if reg.Features.Area {
		a := country.Area
		d.Features.Area = &a
	}

	if reg.Features.Coordinates {
		d.Features.Coordinates = &model.Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}
}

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
		t := mean(temps)
		d.Features.Temperature = &t
	}

	if reg.Features.Precipitation && len(precs) > 0 {
		p := mean(precs)
		d.Features.Precipitation = &p
	}
}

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

func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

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
