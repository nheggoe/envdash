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
var nominatimLimiter = time.Tick(1 * time.Second)

// NominatimClient Interface
type NominatimClient interface {
	Search(ctx context.Context, query string) (float64, float64, error)
	Probe(ctx context.Context) (int, error)
}

// NominatimClientImpl Implementation
type NominatimClientImpl struct {
	baseURL string
	client  *http.Client
}

func NewNominatimClient(baseURL string) *NominatimClientImpl {
	return &NominatimClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut, WithHeaders(map[string]string{
			"User-Agent": "envdash-service",
		})),
	}
}

// API Response Struct
type nominatimResponse []struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

// Search Main Function
func (c *NominatimClientImpl) Search(ctx context.Context, query string) (float64, float64, error) {
	if query == "" {
		return 0, 0, ErrNominatimEmptyQuery
	}
	// Respect rate limit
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

// fetchCoordinates performs the HTTP request and decodes the response
func (c *NominatimClientImpl) fetchCoordinates(ctx context.Context, query string) (nominatimResponse, error) {
	escapedQuery := url.QueryEscape(query)
	fullURL := fmt.Sprintf("%s/search?q=%s&format=json&limit=1", c.baseURL, escapedQuery)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNominatimRequestFailed, err)
	}

	req.Header.Set("User-Agent", "envdash-service")

	res, err := c.client.Do(req)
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

// Probe Health Check
func (c *NominatimClientImpl) Probe(ctx context.Context) (int, error) {
	// Respect rate limit
	<-nominatimLimiter

	fullURL := fmt.Sprintf("%s/search?q=Oslo&format=json&limit=1", c.baseURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return 0, err
	}

	req.Header.Set("User-Agent", "envdash-service")

	res, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	return res.StatusCode, nil
}
