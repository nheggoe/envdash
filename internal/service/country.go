package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/model"
	"time"
)

const (
	defaultTimeout = 2 * time.Second
)

type CountryService interface {
	GetByCountryCode(code string) (model.Country, error)
	GetByCountryCodeBatch(codes ...string) ([]model.Country, error)
}

type CountryImpl struct {
	Client client.CountriesClient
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

func (s CountryImpl) Status() (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	return s.Client.Probe(ctx)
}
