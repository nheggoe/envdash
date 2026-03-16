package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/model"
	"net/http"
)

type CurrencyService interface {
	Service
	GetRates(ctx context.Context, base string, targets ...string) (model.Currency, error)
}

type CurrencyImpl struct {
	Client client.CurrencyClient
}

func (s CurrencyImpl) GetRates(ctx context.Context, base string, targets ...string) (model.Currency, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	return s.Client.GetRates(ctx, base, targets...)
}

func (s CurrencyImpl) Status(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	if status, err := s.Client.Probe(ctx); err != nil || status != http.StatusOK {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
