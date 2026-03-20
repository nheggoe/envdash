package service

import (
	"context"
	"envdash/internal/client"
	"net/http"
)

// NominatimService Interface
type NominatimService interface {
	Service
	GetCoordinates(ctx context.Context, query string) (float64, float64, error)
}

// NominatimImpl Implementation
type NominatimImpl struct {
	Client client.NominatimClient
}

// GetCoordinates Main Function
func (s NominatimImpl) GetCoordinates(ctx context.Context, query string) (float64, float64, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	return s.Client.Search(ctx, query)
}

// Status Health Check
func (s NominatimImpl) Status(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
