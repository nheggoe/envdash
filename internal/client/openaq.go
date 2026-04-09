package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

var ErrOpenAQAPI = fmt.Errorf("openaq API error")

// OpenAQClient Interface
type OpenAQClient interface {
	GetLocations(ctx context.Context, lat, lon float64) ([]OpenAQLocation, error)
}

// OpenAQClientImpl Implementation
type OpenAQClientImpl struct {
	HTTPClient
}

func NewOpenAQClient(baseURL, apiKey string) *OpenAQClientImpl {
	return &OpenAQClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut,
			WithHeaders(map[string]string{"X-API-Key": apiKey}),
		),
	}
}

type OpenAQSensor struct {
	Parameter string  `json:"parameter"`
	LastValue float64 `json:"lastValue"`
}

type OpenAQLocation struct {
	Sensors []OpenAQSensor `json:"sensors"`
}

type openAQResponse struct {
	Results []OpenAQLocation `json:"results"`
}

// GetLocations returns nearby monitoring locations with their sensor readings.
func (c *OpenAQClientImpl) GetLocations(ctx context.Context, lat, lon float64) ([]OpenAQLocation, error) {
	path := fmt.Sprintf(
		"/v3/locations?coordinates=%f,%f&radius=25000",
		lat, lon,
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("openaq request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrOpenAQAPI, res.StatusCode)
	}

	var data openAQResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode openaq response: %w", err)
	}

	return data.Results, nil
}

func (c *OpenAQClientImpl) Status(ctx context.Context) int {
	code, err := c.Probe(ctx, "/v3/locations?limit=1")
	if err != nil {
		slog.Error("openaq probe failed", "error", err)
		return http.StatusServiceUnavailable
	}
	return code
}
