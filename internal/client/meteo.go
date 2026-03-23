package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrInvalidCode = errors.New("invalid code")
	ErrMeteoAPI    = errors.New("meteo API error")
)

// Interface

type MeteoClient interface {
	GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error)
	Probe(ctx context.Context) (int, error)
}

// Implementation

type MeteoClientImpl struct {
	HTTPClient
}

func NewMeteoClient(baseURL string) *MeteoClientImpl {
	return &MeteoClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut),
	}
}

// Internal response struct (external API shape)

type meteoResponse struct {
	Hourly struct {
		Temperature []float64 `json:"temperature_2m"`
		Precip      []float64 `json:"precipitation"`
	} `json:"hourly"`
}

// GetForecast returns RAW hourly data (no aggregation)

func (c *MeteoClientImpl) GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error) {
	path := fmt.Sprintf(
		"/forecast?latitude=%f&longitude=%f&hourly=temperature_2m,precipitation",
		lat, lon,
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, nil, fmt.Errorf("meteo request failed: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%w: status %d", ErrMeteoAPI, res.StatusCode)
	}

	var data meteoResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, nil, fmt.Errorf("decode meteo response: %w", err)
	}

	return data.Hourly.Temperature, data.Hourly.Precip, nil
}

func (c *MeteoClientImpl) Probe(ctx context.Context) (int, error) {
	return c.HTTPClient.Probe(ctx, "meteo", "/forecast?latitude=0&longitude=0&hourly=temperature_2m")
}

// Status returns the service status code, according to the specification,
// return 200 if everything is ok, 500 otherwise
func (c *MeteoClientImpl) Status(ctx context.Context) int {
	status, err := c.Probe(ctx)
	if err != nil {
		return http.StatusInternalServerError
	}
	return status
}
