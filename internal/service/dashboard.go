package service

import (
	"context"
	"envdash/internal/util"
	"errors"
	"fmt"
	"strings"
	"time"

	"envdash/internal/client"
	"envdash/internal/model"
	"envdash/internal/repo"

	"golang.org/x/sync/errgroup"
)

// ErrInvalidCoordinates is returned when country coordinates are missing or invalid
var ErrInvalidCoordinates = errors.New("invalid country coordinates")

// Constants for validation and AQI thresholds.
const (
	minCoordinates = 2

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
// - notifier (webhooks)
type dashboardService struct {
	regRepo        repo.RegistrationRepo
	countryClient  client.CountryClient
	meteoClient    client.MeteoClient
	openAQClient   client.OpenAQClient
	currencyClient client.CurrencyClient
	notifier       Notifier
}

// NewDashboardService initializes a new dashboard service with all dependencies
func NewDashboardService(
	regRepo repo.RegistrationRepo,
	countryClient client.CountryClient,
	meteoClient client.MeteoClient,
	openAQClient client.OpenAQClient,
	currencyClient client.CurrencyClient,
	notifier Notifier,
) DashboardService {
	check := util.MustNotNil("dashboard service")
	check("registration repository", regRepo)
	check("country client", countryClient)
	check("Meteo client", meteoClient)
	check("OpenAQ client", openAQClient)
	check("currency client", currencyClient)
	check("notifier", notifier)
	return &dashboardService{
		regRepo:        regRepo,
		countryClient:  countryClient,
		meteoClient:    meteoClient,
		openAQClient:   openAQClient,
		currencyClient: currencyClient,
		notifier:       notifier,
	}
}

// GetDashboard builds a dashboard from stored config and external data
func (s *dashboardService) GetDashboard(ctx context.Context, id string) (model.Dashboard, error) {

	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("get registration: %w", err)
	}
	if reg.Features == nil {
		reg.Features = &model.Features{}
	}

	countries, err := s.countryClient.GetByCodes(ctx, reg.IsoCode)
	if err != nil {
		return model.Dashboard{}, err
	}
	country := countries[0]
	if reg.Country == "" {
		reg.Country = country.Name.Common
	}
	if reg.IsoCode == "" {
		reg.IsoCode = country.CCA2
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

	// fetch weather, AQ, and currency concurrently (all depend on lat/lon from the country fetch above)
	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error { s.populateWeather(gCtx, &dashboard, reg, lat, lon); return nil })
	g.Go(func() error { s.populateAirQuality(gCtx, &dashboard, reg); return nil })
	g.Go(func() error { s.populateCurrency(gCtx, &dashboard, reg, country); return nil })
	_ = g.Wait()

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

// populateWeather fetches and averages forecast data.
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

	if reg.Features.Temperature && len(temps) > 0 {
		d.Features.Temperature = new(mean(temps))
	}

	if reg.Features.Precipitation && len(precs) > 0 {
		d.Features.Precipitation = new(mean(precs))
	}
}

// populateAirQuality fetches AQ data and computes AQI level.
func (s *dashboardService) populateAirQuality(
	ctx context.Context,
	d *model.Dashboard,
	reg model.Registration,
) {
	if !reg.Features.AirQuality {
		return
	}

	locations, err := s.openAQClient.GetLocations(ctx, reg.IsoCode)
	if err != nil {
		d.Features.AirQuality = &model.AirQuality{PM25: -1, PM10: -1, Level: "unknown"}
		return
	}

	type aqResult struct {
		pm25 []float64
		pm10 []float64
	}

	results := make([]aqResult, len(locations))
	g, gCtx := errgroup.WithContext(ctx)
	for i, loc := range locations {
		sensorMap := buildSensorMap(loc.Sensors)
		g.Go(func() error {
			readings, err := s.openAQClient.GetLatest(gCtx, loc.ID)
			if err != nil {
				return nil
			}
			for _, r := range readings {
				switch sensorMap[r.SensorsID] {
				case string(model.FieldPm25):
					results[i].pm25 = append(results[i].pm25, r.Value)
				case string(model.FieldPm10):
					results[i].pm10 = append(results[i].pm10, r.Value)
				}
			}
			return nil
		})
	}
	_ = g.Wait()

	var pm25Vals, pm10Vals []float64
	for _, r := range results {
		pm25Vals = append(pm25Vals, r.pm25...)
		pm10Vals = append(pm10Vals, r.pm10...)
	}

	pm25 := mean(pm25Vals)
	pm10 := mean(pm10Vals)

	level := "unknown"
	if pm25 > 0 {
		level = computeAQILevel(pm25)
	}

	d.Features.AirQuality = &model.AirQuality{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}
}

// buildSensorMap creates a mapping from sensor ID to parameter name.
func buildSensorMap(sensors []client.OpenAQSensor) map[int]string {
	m := make(map[int]string, len(sensors))
	for _, s := range sensors {
		m[s.ID] = s.Parameter.Name
	}
	return m
}

// populateCurrency converts base currency to requested targets.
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

	resp, err := s.currencyClient.GetRates(ctx, base)
	if err != nil {
		return
	}

	filtered := make(map[string]float64, len(reg.Features.TargetCurrencies))
	for _, target := range reg.Features.TargetCurrencies {
		if rate, ok := resp.Rates[strings.ToUpper(target)]; ok {
			filtered[strings.ToUpper(target)] = rate
		}
	}
	d.Features.TargetCurrencies = filtered
}

// mean computes average of values, returns 0 for empty slices.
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
