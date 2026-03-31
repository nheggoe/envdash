package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/util"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

var (
	ErrInvalidCountryCode = errors.New("invalid country code")
	ErrInvalidRequest     = errors.New("invalid request to API")
	ErrCountryNotFound    = errors.New("country not found")
)

type CountryClient interface {
	GetByCode(ctx context.Context, code string) (model.Country, error)
	GetByName(ctx context.Context, name string) (model.Country, error)
	GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error)
	Probe(ctx context.Context) (int, error)
}

type CountryClientImpl struct {
	HTTPClient
}

func NewCountriesClient(baseURL string) *CountryClientImpl {
	return &CountryClientImpl{NewHTTPClient(baseURL, DefaultTimeOut)}
}

func (c *CountryClientImpl) GetByCode(ctx context.Context, code string) (_ model.Country, err error) {
	res, err := c.GetByCodeBatch(ctx, code)
	if err != nil {
		return
	}
	if len(res) == 0 {
		err = fmt.Errorf("error GetByCode(%q): %w", code, ErrInvalidCountryCode)
		return
	}
	return res[0], nil
}

func (c *CountryClientImpl) GetByName(ctx context.Context, name string) (model.Country, error) {
	path := fmt.Sprintf("/name/%s", name)

	res, err := c.Get(ctx, path)
	if err != nil {
		return model.Country{}, fmt.Errorf("countries request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return model.Country{}, fmt.Errorf("%w: countries API returned %d for name %q", ErrInvalidRequest, res.StatusCode, name)
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return model.Country{}, fmt.Errorf("decode countries: %w", err)
	}
	if len(countries) == 0 {
		return model.Country{}, fmt.Errorf("%w: %q", ErrCountryNotFound, name)
	}
	return countries[0], nil
}

func (c *CountryClientImpl) GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error) {
	for _, code := range codes {
		if !util.IsValidCountryCode(code) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidCountryCode, code)
		}
	}

	path := fmt.Sprintf("/alpha?codes=%s", strings.Join(codes, ","))
	slog.Debug("generated path", "path", path)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("countries request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: countries API returned %d", ErrInvalidRequest, res.StatusCode)
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return nil, fmt.Errorf("decode countries: %w", err)
	}
	return countries, nil
}

func (c *CountryClientImpl) Probe(ctx context.Context) (int, error) {
	return c.HTTPClient.Probe(ctx, "countries", "/alpha/no?fields=name&limit=1")
}

// Status returns the service status code, according to the specification,
// return 200 if everything is ok, 500 otherwise
func (c *CountryClientImpl) Status(ctx context.Context) int {
	status, err := c.Probe(ctx)
	if err != nil {
		return http.StatusInternalServerError
	}
	return status
}
