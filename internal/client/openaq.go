package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

var (
	ErrOpenAQRequestFailed = fmt.Errorf("openaq request failed")
	ErrOpenAQBadStatus     = fmt.Errorf("openaq bad status")
	ErrOpenAQDecodeFailed  = fmt.Errorf("openaq decode failed")
)

// OpenAQClient Interface
type OpenAQClient interface {
	GetAirQuality(ctx context.Context, lat, lon float64) (float64, float64, error)
	Probe(ctx context.Context) (int, error)
}

// OpenAQClientImpl Implementation
type OpenAQClientImpl struct {
	HTTPClient
}

func NewOpenAQClient(baseURL, apiKey string) *OpenAQClientImpl {
	return &OpenAQClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut, WithHeaders(map[string]string{
			"X-API-Key": apiKey,
		})),
	}
}

// API Response Struct
type openAQResponse struct {
	Results []struct {
		Sensors []struct {
			Parameter string  `json:"parameter"`
			LastValue float64 `json:"lastValue"`
		} `json:"sensors"`
	} `json:"results"`
}

// GetAirQuality Main Function
func (c *OpenAQClientImpl) GetAirQuality(ctx context.Context, lat, lon float64) (float64, float64, error) {
	path := fmt.Sprintf(
		"/locations?coordinates=%f,%f&radius=50000",
		lat, lon,
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return -1, -1, fmt.Errorf("%w: %v", ErrOpenAQRequestFailed, err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return -1, -1, fmt.Errorf("%w: status %d", ErrOpenAQBadStatus, res.StatusCode)
	}

	var data openAQResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return -1, -1, fmt.Errorf("%w: %v", ErrOpenAQDecodeFailed, err)
	}

	var pm25Vals []float64
	var pm10Vals []float64

	for _, loc := range data.Results {
		for _, sensor := range loc.Sensors {
			switch sensor.Parameter {
			case "pm25":
				pm25Vals = append(pm25Vals, sensor.LastValue)
			case "pm10":
				pm10Vals = append(pm10Vals, sensor.LastValue)
			}
		}
	}

	// No stations found → required by assignment
	if len(pm25Vals) == 0 && len(pm10Vals) == 0 {
		return -1, -1, nil
	}

	return mean(pm25Vals), mean(pm10Vals), nil
}

// Helper
func mean(values []float64) float64 {
	if len(values) == 0 {
		return -1
	}

	var sum float64
	for _, v := range values {
		sum += v
	}

	return sum / float64(len(values))
}

func (c *OpenAQClientImpl) Probe(ctx context.Context) (int, error) {
	return c.HTTPClient.Probe(ctx, "openaq", "/locations?limit=1")
}

// Status returns the service status code, according to the specification,
// return 200 if everything is ok, 500 otherwise
func (c *OpenAQClientImpl) Status(ctx context.Context) int {
	statusCode, err := c.Probe(ctx)
	if err != nil {
		return http.StatusInternalServerError
	}
	return statusCode
}
