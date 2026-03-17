package service

import (
	"context"
	"envdash/internal/client"
	"net/http"
	// "time" (Will be used later)
)

type MeteoService interface {
	Service
	GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error)
}

type MeteoImpl struct {
	Client client.MeteoClient
}

func (s MeteoImpl) GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	return s.Client.GetForecast(ctx, lat, lon)
}

func (s MeteoImpl) Status(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
