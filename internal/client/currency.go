package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"errors"
	"fmt"
	"net/http"
	"strings"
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
	GetRates(ctx context.Context, base string, targets ...string) (model.Currency, error)
}

// CurrencyClientImpl implements CurrencyClient using the shared HTTP client.
type CurrencyClientImpl struct {
	http HTTPClient
}

func (c *CurrencyClientImpl) Validate(ctx context.Context, currencyCodes ...string) error {
	for _, code := range currencyCodes {
		if _, err := c.GetRates(ctx, code, code); err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidCurrency, code)
		}
	}
	return nil
}

// NewCurrencyClient creates a new currency API client.
func NewCurrencyClient(baseURL string) *CurrencyClientImpl {
	return &CurrencyClientImpl{
		http: NewHTTPClient(baseURL, DefaultTimeOut),
	}
}

// GetRates fetches exchange rates from the currency API.
func (c *CurrencyClientImpl) GetRates(ctx context.Context, base string, targets ...string) (model.Currency, error) {

	if base == "" {
		return model.Currency{}, fmt.Errorf("%w: base currency empty", ErrInvalidCurrency)
	}

	if len(targets) == 0 {
		return model.Currency{}, fmt.Errorf("%w: no target currencies provided", ErrInvalidCurrency)
	}

	base = strings.ToUpper(strings.TrimSpace(base))

	for i := range targets {
		targets[i] = strings.ToUpper(strings.TrimSpace(targets[i]))
	}

	path := fmt.Sprintf("/%s?targets=%s", base, strings.Join(targets, ","))

	res, err := c.http.Get(ctx, path)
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

func (c *CurrencyClientImpl) Probe(ctx context.Context) (int, error) {
	return c.http.Probe(ctx, "currency", "/NOK?targets=EUR")
}

func (c *CurrencyClientImpl) Status(ctx context.Context) int {
	statusCode, err := c.Probe(ctx)
	return statusFromProbe(statusCode, err)
}
