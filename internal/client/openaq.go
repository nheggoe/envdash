package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"golang.org/x/sync/errgroup"
)

var ErrOpenAQAPI = fmt.Errorf("openaq API error")

type OpenAQClient interface {
	GetAirQuality(ctx context.Context, isoCode string) (OpenAQAirQuality, error)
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

// OpenAQAirQuality holds the aggregated sensor readings for a country.
// Computed by the client from locations + latest; cached as a single entry.
type OpenAQAirQuality struct {
	Readings []OpenAQReading `json:"readings"`
}

// OpenAQReading pairs a parameter name (e.g. "pm25") with its value.
type OpenAQReading struct {
	Parameter string  `json:"parameter"`
	Value     float64 `json:"value"`
}

type openAQLocationsResponse struct {
	Results []OpenAQLocation `json:"results"`
}

type openAQLatestResponse struct {
	Results []OpenAQLatestReading `json:"results"`
}

// GetAirQuality fetches locations for a country, then latest readings for
// each location concurrently, and returns all readings with parameter names.
func (c *OpenAQClientImpl) GetAirQuality(ctx context.Context, isoCode string) (OpenAQAirQuality, error) {
	locations, err := c.getLocations(ctx, isoCode)
	if err != nil {
		return OpenAQAirQuality{}, err
	}

	type locResult struct {
		readings []OpenAQReading
	}

	results := make([]locResult, len(locations))
	g, gCtx := errgroup.WithContext(ctx)

	for i, loc := range locations {
		sensorMap := buildSensorMap(loc.Sensors)
		g.Go(func() error {
			latest, err := c.getLatest(gCtx, loc.ID)
			if err != nil {
				return nil
			}
			for _, r := range latest {
				if name, ok := sensorMap[r.SensorsID]; ok {
					results[i].readings = append(results[i].readings, OpenAQReading{
						Parameter: name,
						Value:     r.Value,
					})
				}
			}
			return nil
		})
	}
	_ = g.Wait()

	var all []OpenAQReading
	for _, r := range results {
		all = append(all, r.readings...)
	}

	return OpenAQAirQuality{Readings: all}, nil
}

func (c *OpenAQClientImpl) getLocations(ctx context.Context, isoCode string) ([]OpenAQLocation, error) {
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

func (c *OpenAQClientImpl) getLatest(ctx context.Context, locationID int) ([]OpenAQLatestReading, error) {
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

func buildSensorMap(sensors []OpenAQSensor) map[int]string {
	m := make(map[int]string, len(sensors))
	for _, s := range sensors {
		m[s.ID] = s.Parameter.Name
	}
	return m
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
