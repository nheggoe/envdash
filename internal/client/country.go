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
)

var ErrCountryNotFound = errors.New("country not found")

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
	path := fmt.Sprintf("/v3.1/name/%s", name)

	res, err := c.Get(ctx, path)
	if err != nil {
		return model.Country{}, &APIError{Service: "country", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			return model.Country{}, &APIError{Service: "country", StatusCode: res.StatusCode, Err: fmt.Errorf("%w: %q", ErrCountryNotFound, name)}
		}
		return model.Country{}, newHTTPStatusError("country", res)
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return model.Country{}, &APIError{Service: "country", Err: err}
	}
	if len(countries) == 0 {
		return model.Country{}, &APIError{Service: "country", Err: fmt.Errorf("%w: %q", ErrCountryNotFound, name)}
	}
	return countries[0], nil
}

func (c *CountryClientImpl) GetByCodes(ctx context.Context, codes ...string) ([]model.Country, error) {
	path := fmt.Sprintf("/v3.1/alpha?codes=%s", strings.Join(codes, ","))
	slog.Debug("generated path", slog.String("path", path))

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, &APIError{Service: "country", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			return nil, &APIError{Service: "country", StatusCode: res.StatusCode, Err: fmt.Errorf("%w: %q", ErrCountryNotFound, strings.Join(codes, ","))}
		}
		return nil, newHTTPStatusError("country", res)
	}

	var countries []model.Country
	if err := json.NewDecoder(res.Body).Decode(&countries); err != nil {
		return nil, &APIError{Service: "country", Err: err}
	}
	if len(countries) == 0 {
		return nil, &APIError{Service: "country", Err: fmt.Errorf("%w: %q", ErrCountryNotFound, strings.Join(codes, ","))}
	}
	return countries, nil
}

func (c *CountryClientImpl) Status(ctx context.Context) int {
	res, err := c.Get(ctx, "/v3.1/alpha/no?fields=name&limit=1")
	if err != nil {
		slog.Error("countries probe failed", slog.Any("err", err))
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
