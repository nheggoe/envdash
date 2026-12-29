package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type MeteoClient interface {
	GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error)
}

type MeteoClientImpl struct {
	HTTPClient
}

func NewMeteoClient(baseURL string) *MeteoClientImpl {
	return &MeteoClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut),
	}
}

type meteoResponse struct {
	Hourly struct {
		Temperature []float64 `json:"temperature_2m"`
		Precip      []float64 `json:"precipitation"`
	} `json:"hourly"`
}

func (c *MeteoClientImpl) GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error) {
	path := fmt.Sprintf(
		"/v1/forecast?latitude=%f&longitude=%f&hourly=temperature_2m,precipitation",
		lat, lon,
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, nil, &APIError{Service: "meteo", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, nil, newHTTPStatusError("meteo", res)
	}

	var data meteoResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, nil, &APIError{Service: "meteo", Err: err}
	}

	return data.Hourly.Temperature, data.Hourly.Precip, nil
}

func (c *MeteoClientImpl) Status(ctx context.Context) int {
	res, err := c.Get(ctx, "/v1/forecast?latitude=0&longitude=0&hourly=temperature_2m")
	if err != nil {
		slog.Error("meteo probe failed", slog.Any("err", err))
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
