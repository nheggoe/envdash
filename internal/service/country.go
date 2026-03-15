package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/model"
	"net/http"
	"time"
)

const (
	defaultTimeout = 2 * time.Second
)

type CountryService interface {
	Service
	GetByCountryCode(ctx context.Context, code string) (model.Country, error)
	GetByCountryCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error)
}

type CountryImpl struct {
	Client client.CountryClient
}

func (s CountryImpl) GetByCountryCode(ctx context.Context, code string) (model.Country, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	return s.Client.GetByCode(ctx, code)
}

func (s CountryImpl) GetByCountryCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	return s.Client.GetByCodeBatch(ctx, codes...)
}

func (s CountryImpl) Status(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
