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
	GetByCountryCode(code string) (model.Country, error)
	GetByCountryCodeBatch(codes ...string) ([]model.Country, error)
}

type CountryImpl struct {
	Client client.CountryClient
}

func (s CountryImpl) GetByCountryCode(code string) (model.Country, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	return s.Client.GetByCode(ctx, code)
}
func (s CountryImpl) GetByCountryCodeBatch(codes ...string) ([]model.Country, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	return s.Client.GetByCodeBatch(ctx, codes...)
}

func (s CountryImpl) Status() int {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}
	return http.StatusOK
}
