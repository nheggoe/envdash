package service

import (
	"context"
	"envdash/internal/client"
	"net/http"
)

// EPA PM2.5 concentration breakpoints (µg/m³)
// Used to classify air quality levels based on standard AQI categories.
const (
	pm25GoodMax          = 12.0
	pm25ModerateMax      = 35.4
	pm25USGMax           = 55.4 // Unhealthy for Sensitive Groups
	pm25UnhealthyMax     = 150.4
	pm25VeryUnhealthyMax = 250.4
)

// OpenAQService defines the contract for air quality operations.
// It wraps the client layer and applies business logic such as AQI classification.
type OpenAQService interface {
	Service
	GetAirQuality(ctx context.Context, lat, lon float64) (float64, float64, string, error)
}

// OpenAQImpl is the concrete implementation of OpenAQService.
// It delegates data fetching to the client and applies domain-specific transformations.
type OpenAQImpl struct {
	Client client.OpenAQClient
}

// GetAirQuality retrieves PM2.5 and PM10 values for a given location,
// then computes the corresponding AQI level based on PM2.5.
// Returns -1 values and "unknown" level if data is unavailable or request fails.
func (s OpenAQImpl) GetAirQuality(ctx context.Context, lat, lon float64) (float64, float64, string, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	pm25, pm10, err := s.Client.GetAirQuality(ctx, lat, lon)
	if err != nil {
		return -1, -1, "unknown", err
	}

	level := calculateAQLevel(pm25)

	return pm25, pm10, level, nil
}

// Status performs a lightweight health check against the OpenAQ API.
// Returns HTTP 200 if the upstream service is reachable, otherwise 500.
func (s OpenAQImpl) Status(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}

// calculateAQLevel classifies air quality based on PM2.5 concentration
// using EPA-defined breakpoint ranges.
// Returns "unknown" for invalid or missing values.
func calculateAQLevel(pm25 float64) string {
	if pm25 < 0 {
		return "unknown"
	}

	switch {
	case pm25 <= pm25GoodMax:
		return "Good"
	case pm25 <= pm25ModerateMax:
		return "Moderate"
	case pm25 <= pm25USGMax:
		return "Unhealthy for Sensitive Groups"
	case pm25 <= pm25UnhealthyMax:
		return "Unhealthy"
	case pm25 <= pm25VeryUnhealthyMax:
		return "Very Unhealthy"
	default:
		return "Hazardous"
	}
}
