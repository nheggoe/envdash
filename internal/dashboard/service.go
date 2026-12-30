package dashboard

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"envdash/internal/client"
	"envdash/internal/notification"
	"envdash/internal/registration"
	"envdash/internal/util"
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

// RegistrationReader loads the configuration used to build a dashboard.
type RegistrationReader interface {
	Get(ctx context.Context, id string) (registration.Registration, error)
}

// Notifier handles dashboard retrievals and threshold checks.
type Notifier interface {
	Notify(ctx context.Context, event notification.Event, country string, at time.Time)
	CheckThresholds(ctx context.Context, isoCode string, readings notification.Measurements)
}

// CountryLookup fetches the country a dashboard is for.
type CountryLookup interface {
	GetByCodes(ctx context.Context, codes ...string) ([]client.Country, error)
}

// ForecastProvider fetches hourly temperature and precipitation.
type ForecastProvider interface {
	GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error)
}

// AirQualityProvider fetches the latest air quality readings near a point.
type AirQualityProvider interface {
	GetAirQuality(ctx context.Context, lat, lon float64) (client.OpenAQAirQuality, error)
}

// Geocoder resolves a place name to coordinates.
type Geocoder interface {
	Search(ctx context.Context, query string) (float64, float64, error)
}

// RateProvider fetches exchange rates for a base currency.
type RateProvider interface {
	GetRates(ctx context.Context, base string) (client.Currency, error)
}

// Service assembles dashboards from registrations and upstream data.
type Service struct {
	regRepo         RegistrationReader
	countryClient   CountryLookup
	meteoClient     ForecastProvider
	openAQClient    AirQualityProvider
	nominatimClient Geocoder
	currencyClient  RateProvider
	notifier        Notifier
}

// NewService initializes a new dashboard service with all dependencies
func NewService(
	regRepo RegistrationReader,
	countryClient CountryLookup,
	meteoClient ForecastProvider,
	openAQClient AirQualityProvider,
	nominatimClient Geocoder,
	currencyClient RateProvider,
	notifier Notifier,
) *Service {
	check := util.MustNotNil("dashboard service")
	check("registration repository", regRepo)
	check("country client", countryClient)
	check("Meteo client", meteoClient)
	check("OpenAQ client", openAQClient)
	check("Nominatim client", nominatimClient)
	check("currency client", currencyClient)
	check("notifier", notifier)
	return &Service{
		regRepo:         regRepo,
		countryClient:   countryClient,
		meteoClient:     meteoClient,
		openAQClient:    openAQClient,
		nominatimClient: nominatimClient,
		currencyClient:  currencyClient,
		notifier:        notifier,
	}
}

// GetDashboard builds a dashboard from stored config and external data
func (s *Service) GetDashboard(ctx context.Context, id string) (Dashboard, error) {

	reg, err := s.regRepo.Get(ctx, id)
	if err != nil {
		return Dashboard{}, fmt.Errorf("get registration: %w", err)
	}
	if reg.Features == nil {
		reg.Features = &registration.Features{}
	}

	countries, err := s.countryClient.GetByCodes(ctx, reg.IsoCode)
	if err != nil {
		return Dashboard{}, err
	}
	country := countries[0]
	if reg.Country == "" {
		reg.Country = country.Name.Common
	}
	if reg.IsoCode == "" {
		reg.IsoCode = country.CCA2
	}

	if len(country.LatLng) < minCoordinates {
		return Dashboard{}, ErrInvalidCoordinates
	}

	lat := country.LatLng[0]
	lon := country.LatLng[1]

	timeStamp := time.Now()

	dashboard := Dashboard{
		Country:       reg.Country,
		IsoCode:       reg.IsoCode,
		Features:      Features{},
		LastRetrieval: util.FormatTime(timeStamp),
	}

	s.populateCountryData(&dashboard, reg, country, lat, lon)

	g, gCtx := errgroup.WithContext(ctx)
	g.Go(func() error { s.populateWeather(gCtx, &dashboard, reg, lat, lon); return nil })
	g.Go(func() error { s.populateAirQuality(gCtx, &dashboard, reg, country, lat, lon); return nil })
	g.Go(func() error { s.populateCurrency(gCtx, &dashboard, reg, country); return nil })
	_ = g.Wait()

	// Trigger threshold events before invoke
	s.notifier.CheckThresholds(ctx, reg.IsoCode, dashboard.Features.measurements())

	// Always trigger INVOKE event
	s.notifier.Notify(ctx, notification.EventInvoke, reg.IsoCode, timeStamp)

	return dashboard, nil
}

// populateCountryData fills static country fields
func (s *Service) populateCountryData(
	d *Dashboard,
	reg registration.Registration,
	country client.Country,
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
		d.Features.Coordinates = &Coordinates{
			Latitude:  lat,
			Longitude: lon,
		}
	}
}

// populateWeather fetches and averages forecast data.
func (s *Service) populateWeather(
	ctx context.Context,
	d *Dashboard,
	reg registration.Registration,
	lat, lon float64,
) {
	if !reg.Features.Temperature && !reg.Features.Precipitation {
		return
	}

	temps, precs, err := s.meteoClient.GetForecast(ctx, lat, lon)
	if err != nil {
		slog.Error("weather fetch failed",
			slog.Float64("lat", lat),
			slog.Float64("lon", lon),
			slog.Any("err", err),
		)
		return
	}

	if reg.Features.Temperature && len(temps) > 0 {
		d.Features.Temperature = new(roundTo(mean(temps), 1))
	}

	if reg.Features.Precipitation && len(precs) > 0 {
		d.Features.Precipitation = new(roundTo(mean(precs), 1))
	}
}

// populateAirQuality geocodes the capital via Nominatim, then queries OpenAQ
// for nearby stations. Falls back to the country centroid if the capital cannot
// be resolved.
func (s *Service) populateAirQuality(
	ctx context.Context,
	d *Dashboard,
	reg registration.Registration,
	country client.Country,
	centroidLat, centroidLon float64,
) {
	if !reg.Features.AirQuality {
		return
	}

	lat, lon := centroidLat, centroidLon
	if len(country.Capital) > 0 {
		if cLat, cLon, err := s.nominatimClient.Search(ctx, country.Capital[0]); err == nil {
			lat, lon = cLat, cLon
		} else {
			slog.Warn("nominatim geocode failed, using centroid",
				slog.String("capital", country.Capital[0]),
				slog.Any("err", err),
			)
		}
	}

	aq, err := s.openAQClient.GetAirQuality(ctx, lat, lon)
	if err != nil {
		slog.Error("air quality fetch failed",
			slog.Float64("lat", lat),
			slog.Float64("lon", lon),
			slog.Any("err", err),
		)
		d.Features.AirQuality = &AirQuality{PM25: -1, PM10: -1, Level: "unknown"}
		return
	}

	var pm25Vals, pm10Vals []float64
	for _, r := range aq.Readings {
		if r.Value < 0 {
			continue
		}
		switch r.Parameter {
		case string(notification.FieldPm25):
			pm25Vals = append(pm25Vals, r.Value)
		case string(notification.FieldPm10):
			pm10Vals = append(pm10Vals, r.Value)
		}
	}
	if len(pm25Vals) == 0 && len(pm10Vals) == 0 {
		d.Features.AirQuality = &AirQuality{PM25: -1, PM10: -1, Level: "unknown"}
		return
	}

	pm25 := roundTo(mean(pm25Vals), 1)
	pm10 := roundTo(mean(pm10Vals), 1)

	level := "unknown"
	if pm25 > 0 {
		level = computeAQILevel(pm25)
	}

	d.Features.AirQuality = &AirQuality{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}
}

// populateCurrency converts base currency to requested targets.
func (s *Service) populateCurrency(
	ctx context.Context,
	d *Dashboard,
	reg registration.Registration,
	country client.Country,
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
		slog.Error("currency fetch failed",
			slog.String("base", base),
			slog.Any("err", err),
		)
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

func roundTo(val float64, decimals int) float64 {
	shift := math.Pow10(decimals)
	return math.Round(val*shift) / shift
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

// measurements passes only available threshold values to the notifier.
// A missing reading must remain distinct from a measured zero.
func (f Features) measurements() notification.Measurements {
	m := make(notification.Measurements)
	if f.Temperature != nil {
		m[notification.FieldTemperature] = *f.Temperature
	}
	if f.Precipitation != nil {
		m[notification.FieldPrecipitation] = *f.Precipitation
	}
	if f.AirQuality != nil {
		m[notification.FieldPm25] = f.AirQuality.PM25
		m[notification.FieldPm10] = f.AirQuality.PM10
	}
	return m
}
