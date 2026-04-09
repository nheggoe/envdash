package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

var ErrOpenAQAPI = fmt.Errorf("openaq API error")

type OpenAQClient interface {
	GetLocations(ctx context.Context, isoCode string) ([]OpenAQLocation, error)
	GetLatest(ctx context.Context, locationID int) ([]OpenAQLatestReading, error)
}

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

type OpenAQParameter struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type OpenAQSensor struct {
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	Parameter OpenAQParameter `json:"parameter"`
}

type OpenAQLocation struct {
	ID      int            `json:"id"`
	Name    string         `json:"name"`
	Sensors []OpenAQSensor `json:"sensors"`
}

type OpenAQLatestReading struct {
	SensorsID int     `json:"sensorsId"`
	Value     float64 `json:"value"`
}

type openAQLocationsResponse struct {
	Results []OpenAQLocation `json:"results"`
}

type openAQLatestResponse struct {
	Results []OpenAQLatestReading `json:"results"`
}

func (c *OpenAQClientImpl) GetLocations(ctx context.Context, isoCode string) ([]OpenAQLocation, error) {
	path := fmt.Sprintf("/v3/locations?iso=%s&limit=10", isoCode)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("openaq locations request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrOpenAQAPI, res.StatusCode)
	}

	var data openAQLocationsResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode openaq locations: %w", err)
	}

	return data.Results, nil
}

func (c *OpenAQClientImpl) GetLatest(ctx context.Context, locationID int) ([]OpenAQLatestReading, error) {
	path := fmt.Sprintf("/v3/locations/%d/latest", locationID)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("openaq latest request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: status %d", ErrOpenAQAPI, res.StatusCode)
	}

	var data openAQLatestResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("decode openaq latest: %w", err)
	}

	return data.Results, nil
}

func (c *OpenAQClientImpl) Status(ctx context.Context) int {
	res, err := c.Get(ctx, "/v3/locations?limit=1")
	if err != nil {
		slog.Error("openaq probe failed", "error", err)
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
