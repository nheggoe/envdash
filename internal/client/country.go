package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

type ErrCountryLookup struct {
	reason string
}

func NewErrCountryLookup(reason string) *ErrCountryLookup {
	return &ErrCountryLookup{reason: reason}
}

func (err *ErrCountryLookup) Error() string {
	return err.reason
}

type CountryClient interface {
	GetByCodes(ctx context.Context, codes ...string) ([]model.Country, error)
	GetByName(ctx context.Context, name string) (model.Country, error)
}

type CountryClientImpl struct {
	HTTPClient
}

func NewCountriesClient(baseURL string) *CountryClientImpl {
	return &CountryClientImpl{NewHTTPClient(baseURL, DefaultTimeOut)}
}

func (c *CountryClientImpl) GetByName(ctx context.Context, name string) (model.Country, error) {
	path := fmt.Sprintf("/name/%s", name)

	res, err := c.Get(ctx, path)
	if err != nil {
		return model.Country{}, fmt.Errorf("countries request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return model.Country{}, &ErrCountryLookup{reason: fmt.Sprintf("invalid country: %q", name)}
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return model.Country{}, fmt.Errorf("decode countries: %w", err)
	}
	if len(countries) == 0 {
		return model.Country{}, &ErrCountryLookup{reason: fmt.Sprintf("invalid country: %q", name)}
	}
	return countries[0], nil
}

func (c *CountryClientImpl) GetByCodes(ctx context.Context, codes ...string) ([]model.Country, error) {
	path := fmt.Sprintf("/alpha?codes=%s", strings.Join(codes, ","))
	slog.Debug("generated path", "path", path)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("countries request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, &ErrCountryLookup{reason: fmt.Sprintf("invalid ISO 3166-1 alpha-2 code: %q", strings.Join(codes, ","))}
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return nil, fmt.Errorf("decode countries: %w", err)
	}
	if len(countries) == 0 {
		return nil, &ErrCountryLookup{reason: fmt.Sprintf("no countries found for codes: %q", strings.Join(codes, ","))}
	}
	return countries, nil
}

func (c *CountryClientImpl) Probe(ctx context.Context) (int, error) {
	return c.HTTPClient.Probe(ctx, "countries", "/alpha/no?fields=name&limit=1")
}

// Status returns the upstream probe status code, or 503 if the probe fails.
func (c *CountryClientImpl) Status(ctx context.Context) int {
	status, err := c.Probe(ctx)
	return statusFromProbe(status, err)
}
