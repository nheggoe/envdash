package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var (
	ErrNominatimRequestFailed = fmt.Errorf("nominatim request failed")
	ErrNominatimBadStatus     = fmt.Errorf("nominatim bad status")
	ErrNominatimDecodeFailed  = fmt.Errorf("nominatim decode failed")
	ErrNominatimEmptyQuery    = fmt.Errorf("nominatim query cannot be empty")
	ErrNominatimNoResults     = fmt.Errorf("nominatim no results found")
)

type NominatimClient interface {
	Search(ctx context.Context, query string) (float64, float64, error)
}

type NominatimClientImpl struct {
	HTTPClient
}

func NewNominatimClient(baseURL string) *NominatimClientImpl {
	return &NominatimClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut,
			WithHeaders(map[string]string{"User-Agent": "envdash-service"}),
			WithRateLimit(1*time.Second),
		),
	}
}

type nominatimResponse []struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

func (c *NominatimClientImpl) Search(ctx context.Context, query string) (float64, float64, error) {
	if query == "" {
		return 0, 0, ErrNominatimEmptyQuery
	}

	data, err := c.fetchCoordinates(ctx, query)
	if err != nil {
		return 0, 0, err
	}
	if len(data) == 0 {
		return 0, 0, ErrNominatimNoResults
	}

	lat, err := strconv.ParseFloat(data[0].Lat, 64)
	if err != nil {
		return 0, 0, err
	}
	lon, err := strconv.ParseFloat(data[0].Lon, 64)
	if err != nil {
		return 0, 0, err
	}
	return lat, lon, nil
}

func (c *NominatimClientImpl) fetchCoordinates(ctx context.Context, query string) (nominatimResponse, error) {
	path := fmt.Sprintf("/search?q=%s&format=json&limit=1", url.QueryEscape(query))

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNominatimRequestFailed, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrNominatimBadStatus, res.StatusCode)
	}

	var data nominatimResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNominatimDecodeFailed, err)
	}
	return data, nil
}

func (c *NominatimClientImpl) Status(ctx context.Context) int {
	res, err := c.Get(ctx, "/search?q=Oslo&format=json&limit=1")
	if err != nil {
		slog.Error("nominatim probe failed", "error", err)
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
