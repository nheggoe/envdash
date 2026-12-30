package client

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
)

var ErrCountryNotFound = errors.New("country not found")

type Country struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	CCA2       string    `json:"cca2"`
	LatLng     []float64 `json:"latlng"`
	Capital    []string  `json:"capital"`
	Population int       `json:"population"`
	Area       float64   `json:"area"`

	Currencies map[string]struct {
		Name   string `json:"name"`
		Symbol string `json:"symbol"`
	} `json:"currencies"`
}

type CountryClient interface {
	GetByCodes(ctx context.Context, codes ...string) ([]Country, error)
	GetByName(ctx context.Context, name string) (Country, error)
}

type CountryClientImpl struct {
	HTTPClient
}

func NewCountriesClient(baseURL string) *CountryClientImpl {
	return &CountryClientImpl{NewHTTPClient(baseURL, DefaultTimeout)}
}

func (c *CountryClientImpl) GetByName(ctx context.Context, name string) (Country, error) {
	path := fmt.Sprintf("/v3.1/name/%s", name)

	res, err := c.Get(ctx, path)
	if err != nil {
		return Country{}, &APIError{Service: "country", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusNotFound {
			return Country{}, &APIError{Service: "country", StatusCode: res.StatusCode, Err: fmt.Errorf("%w: %q", ErrCountryNotFound, name)}
		}
		return Country{}, newHTTPStatusError("country", res)
	}

	var countries []Country
	if err := json.UnmarshalRead(res.Body, &countries); err != nil {
		return Country{}, &APIError{Service: "country", Err: err}
	}
	if len(countries) == 0 {
		return Country{}, &APIError{Service: "country", Err: fmt.Errorf("%w: %q", ErrCountryNotFound, name)}
	}
	return countries[0], nil
}

func (c *CountryClientImpl) GetByCodes(ctx context.Context, codes ...string) ([]Country, error) {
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

	var countries []Country
	if err := json.UnmarshalRead(res.Body, &countries); err != nil {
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
