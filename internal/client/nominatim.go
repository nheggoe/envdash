package client

import (
	"context"
	"encoding/json"
	"fmt"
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

// Nominatim allows only 1 request per second
var nominatimLimiter = time.Tick(1 * time.Second) //nolint:staticcheck

type NominatimClient interface {
	Search(ctx context.Context, query string) (float64, float64, error)
	Probe(ctx context.Context) (int, error)
}

type NominatimClientImpl struct {
	HTTPClient
}

func NewNominatimClient(baseURL string) *NominatimClientImpl {
	return &NominatimClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut, WithHeaders(map[string]string{
			"User-Agent": "envdash-service",
		})),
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
	<-nominatimLimiter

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
		return nil, fmt.Errorf("%w: %v", ErrNominatimRequestFailed, err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrNominatimBadStatus, res.StatusCode)
	}

	var data nominatimResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNominatimDecodeFailed, err)
	}
	return data, nil
}

func (c *NominatimClientImpl) Status(ctx context.Context) int {
	statusCode, err := c.Probe(ctx, "nominatim", "/search?q=Oslo&format=json&limit=1")
	if err != nil {
		return http.StatusInternalServerError
	}
	return statusCode
}
