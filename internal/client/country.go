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
)

type CountryClient interface {
	GetByCode(ctx context.Context, code string) (model.Country, error)
	GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error)
	Probe(ctx context.Context) (int, error)
}

type CountryClientImpl struct {
	http HTTPClient
}

func NewCountriesClient(baseURL string, c *http.Client) *CountryClientImpl {
	return &CountryClientImpl{http: NewHTTPClient(baseURL, DefaultTimeOut)}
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

func (c *CountryClientImpl) GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error) {
	for _, code := range codes {
		if !util.IsValidCountryCode(code) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidCountryCode, code)
		}
	}

	url := fmt.Sprintf("%s/alpha?codes=%s", c.http.baseURL, strings.Join(codes, ","))
	slog.Debug("generated url", "url", url)

	res, err := c.http.Get(ctx, url)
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
	return c.http.Probe(ctx, "countries", c.http.baseURL+"/alpha/no?fields=name&limit=1")
}
