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
	// ErrInvalidCurrency is returned when the currency request is invalid
	// or the upstream API returns an unexpected response.
	ErrInvalidCurrency = errors.New("invalid currency request")

	// ErrEmptyRates is returned when the currency API responds without rates.
	ErrEmptyRates = errors.New("currency API returned empty rates")
)

// CurrencyClient defines the interface for interacting with the currency API.
type CurrencyClient interface {
	GetRates(ctx context.Context, base string) (model.Currency, error)
}

// CurrencyClientImpl implements CurrencyClient using the shared HTTP client.
type CurrencyClientImpl struct {
	HTTPClient
}

func (c *CurrencyClientImpl) Validate(ctx context.Context, currencyCodes ...string) error {
	g, gCtx := errgroup.WithContext(ctx)
	for _, code := range currencyCodes {
		g.Go(func() error {
			if _, err := c.GetRates(gCtx, code); err != nil {
				return fmt.Errorf("%w: %q", ErrInvalidCurrency, code)
			}
			return nil
		})
	}
	return g.Wait()
}

// NewCurrencyClient creates a new currency API client.
func NewCurrencyClient(baseURL string) *CurrencyClientImpl {
	return &CurrencyClientImpl{NewHTTPClient(baseURL, DefaultTimeOut)}
}

// GetRates fetches all exchange rates for a base currency.
func (c *CurrencyClientImpl) GetRates(ctx context.Context, base string) (model.Currency, error) {
	if base == "" {
		return model.Currency{}, fmt.Errorf("%w: base currency empty", ErrInvalidCurrency)
	}

	base = strings.ToUpper(strings.TrimSpace(base))
	path := fmt.Sprintf("/currency/%s", base)

	res, err := c.Get(ctx, path)
	if err != nil {
		return model.Currency{}, fmt.Errorf("currency request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return model.Currency{}, fmt.Errorf(
			"%w: currency API returned %d",
			ErrInvalidCurrency,
			res.StatusCode,
		)
	}

	var currency model.Currency
	if err := json.NewDecoder(res.Body).Decode(&currency); err != nil {
		return model.Currency{}, fmt.Errorf("decode currency: %w", err)
	}

	if currency.Rates == nil {
		return model.Currency{}, ErrEmptyRates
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
