package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"golang.org/x/sync/errgroup"
)

var (
	ErrCurrencyInvalid    = errors.New("invalid currency")
	ErrCurrencyEmptyRates = errors.New("empty rates")
)

type CurrencyClient interface {
	GetRates(ctx context.Context, base string) (model.Currency, error)
}

type CurrencyClientImpl struct {
	HTTPClient
}

func ValidateCurrencies(ctx context.Context, c CurrencyClient, codes ...string) error {
	g, gCtx := errgroup.WithContext(ctx)
	for _, code := range codes {
		g.Go(func() error {
			if _, err := c.GetRates(gCtx, code); err != nil {
				if isClientError(err) {
					return fmt.Errorf("%w: %q", ErrCurrencyInvalid, code)
				}
				return fmt.Errorf("validate currency %q: %w", code, err)
			}
			return nil
		})
	}
	return g.Wait()
}

func isClientError(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.StatusCode >= http.StatusBadRequest && apiErr.StatusCode < http.StatusInternalServerError
}

func (c *CurrencyClientImpl) Validate(ctx context.Context, currencyCodes ...string) error {
	return ValidateCurrencies(ctx, c, currencyCodes...)
}

func NewCurrencyClient(baseURL string) *CurrencyClientImpl {
	return &CurrencyClientImpl{NewHTTPClient(baseURL, DefaultTimeOut)}
}

func (c *CurrencyClientImpl) GetRates(ctx context.Context, base string) (model.Currency, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	path := fmt.Sprintf("/currency/%s", base)

	res, err := c.Get(ctx, path)
	if err != nil {
		return model.Currency{}, &APIError{Service: "currency", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return model.Currency{}, newHTTPStatusError("currency", res)
	}

	var currency model.Currency
	if err := json.NewDecoder(res.Body).Decode(&currency); err != nil {
		return model.Currency{}, &APIError{Service: "currency", Err: err}
	}

	if currency.Rates == nil {
		return model.Currency{}, &APIError{Service: "currency", Err: ErrCurrencyEmptyRates}
	}

	return currency, nil
}

func (c *CurrencyClientImpl) Status(ctx context.Context) int {
	res, err := c.Get(ctx, "/currency/NOK")
	if err != nil {
		slog.Error("currency probe failed", "error", err)
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
