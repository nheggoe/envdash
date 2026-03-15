package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/util"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type CountryClient interface {
	GetByCode(ctx context.Context, code string) (model.Country, error)
	GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error)
	Probe(ctx context.Context) (int, error)
}

type CountryClientImpl struct {
	Base
}

func NewCountriesClient(baseURL string, c *http.Client) *CountryClientImpl {
	return &CountryClientImpl{NewBase(baseURL, c)}
}

func (c *CountryClientImpl) GetByCode(ctx context.Context, code string) (_ model.Country, err error) {
	res, err := c.GetByCodeBatch(ctx, code)
	if err != nil {
		return
	}
	if len(res) == 0 {
		err = fmt.Errorf("no country found for code %q", code)
		return
	}
	return res[0], nil
}

func (c *CountryClientImpl) GetByCodeBatch(ctx context.Context, codes ...string) ([]model.Country, error) {
	for _, code := range codes {
		if !util.IsValidCountryCode(code) {
			return nil, fmt.Errorf("invalid country code %q", code)
		}
	}

	url := fmt.Sprintf("%s/alpha?codes=%s", c.BaseURL, strings.Join(codes, ","))
	log.Printf("generated url: %q", url)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("countries request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("countries API returned %d", res.StatusCode)
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return nil, fmt.Errorf("decode countries: %w", err)
	}
	return countries, nil
}

func (c *CountryClientImpl) Probe(ctx context.Context) (int, error) {
	return Probe(ctx, c.HTTP, "countries", c.BaseURL+"/alpha/no?fields=name&limit=1")
}
