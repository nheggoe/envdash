package client

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"time"

	"golang.org/x/sync/errgroup"
)

const (
	openAQFreshnessWindow = 24 * time.Hour
	openAQMaxLocations    = 10
	openAQLocationsLimit  = 100
	openAQMaxPages        = 20
	openAQMaxRadius       = 25000
)

type OpenAQClient interface {
	GetAirQuality(ctx context.Context, lat, lon float64) (OpenAQAirQuality, error)
}

type OpenAQClientImpl struct {
	HTTPClient
	now func() time.Time
}

func NewOpenAQClient(baseURL, apiKey string) *OpenAQClientImpl {
	return &OpenAQClientImpl{
		HTTPClient: NewHTTPClient(baseURL, DefaultTimeOut,
			WithHeaders(map[string]string{"X-API-Key": apiKey}),
		),
		now: time.Now,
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
	ID           int             `json:"id"`
	Name         string          `json:"name"`
	Sensors      []OpenAQSensor  `json:"sensors"`
	DatetimeLast *openAQDateTime `json:"datetimeLast"`
}

type openAQDateTime struct {
	UTC   string `json:"utc"`
	Local string `json:"local"`
}

type OpenAQLatestReading struct {
	Datetime  openAQDateTime `json:"datetime"`
	SensorsID int            `json:"sensorsId"`
	Value     float64        `json:"value"`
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
func (c *OpenAQClientImpl) GetAirQuality(ctx context.Context, lat, lon float64) (OpenAQAirQuality, error) {
	cutoff := c.cutoffTime()
	locations, err := c.getLocations(ctx, lat, lon, cutoff)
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
			latest, err := c.getLatest(gCtx, loc.ID, cutoff)
			if err != nil {
				return err
			}
			for _, r := range latest {
				if readingTimeBefore(r, cutoff) {
					continue
				}
				if r.Value < 0 {
					continue
				}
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
	if err := g.Wait(); err != nil {
		return OpenAQAirQuality{}, err
	}

	var all []OpenAQReading
	for _, r := range results {
		all = append(all, r.readings...)
	}

	return OpenAQAirQuality{Readings: all}, nil
}

func (c *OpenAQClientImpl) getLocations(ctx context.Context, lat, lon float64, cutoff time.Time) ([]OpenAQLocation, error) {
	recent := make([]OpenAQLocation, 0, openAQMaxLocations)
	for page := 1; page <= openAQMaxPages && len(recent) < openAQMaxLocations; page++ {
		locations, err := c.getLocationsPage(ctx, lat, lon, page)
		if err != nil {
			return nil, err
		}
		if len(locations) == 0 {
			break
		}

		sortOpenAQLocationsByLatest(locations)
		for _, loc := range locations {
			if !locationAtOrAfter(loc, cutoff) {
				continue
			}
			recent = append(recent, loc)
			if len(recent) == openAQMaxLocations {
				break
			}
		}

		if len(locations) < openAQLocationsLimit {
			break
		}
	}

	sortOpenAQLocationsByLatest(recent)
	return recent, nil
}

func (c *OpenAQClientImpl) getLocationsPage(ctx context.Context, lat, lon float64, page int) ([]OpenAQLocation, error) {
	path := fmt.Sprintf(
		"/v3/locations?coordinates=%f,%f&radius=%d&limit=%d&page=%d",
		lat, lon, openAQMaxRadius,
		openAQLocationsLimit,
		page,
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, &APIError{Service: "openaq", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, newHTTPStatusError("openaq", res)
	}

	var data openAQLocationsResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, &APIError{Service: "openaq", Err: err}
	}

	return data.Results, nil
}

func (c *OpenAQClientImpl) getLatest(ctx context.Context, locationID int, cutoff time.Time) ([]OpenAQLatestReading, error) {
	path := fmt.Sprintf(
		"/v3/locations/%d/latest?datetime_min=%s",
		locationID,
		url.QueryEscape(cutoff.Format(time.RFC3339)),
	)

	res, err := c.Get(ctx, path)
	if err != nil {
		return nil, &APIError{Service: "openaq", Err: err}
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, newHTTPStatusError("openaq", res)
	}

	var data openAQLatestResponse
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, &APIError{Service: "openaq", Err: err}
	}

	return data.Results, nil
}

func (c *OpenAQClientImpl) cutoffTime() time.Time {
	now := time.Now
	if c.now != nil {
		now = c.now
	}
	return now().UTC().Add(-openAQFreshnessWindow)
}

func locationTime(loc OpenAQLocation) (time.Time, bool) {
	if loc.DatetimeLast == nil {
		return time.Time{}, false
	}
	return loc.DatetimeLast.Time()
}

func readingTimeBefore(reading OpenAQLatestReading, cutoff time.Time) bool {
	timestamp, ok := reading.Datetime.Time()
	return ok && timestamp.Before(cutoff)
}

func locationAtOrAfter(loc OpenAQLocation, cutoff time.Time) bool {
	timestamp, ok := locationTime(loc)
	return ok && !timestamp.Before(cutoff)
}

func (dt openAQDateTime) Time() (time.Time, bool) {
	if dt.UTC == "" {
		return time.Time{}, false
	}

	timestamp, err := time.Parse(time.RFC3339, dt.UTC)
	if err != nil {
		return time.Time{}, false
	}
	return timestamp, true
}

func sortOpenAQLocationsByLatest(locations []OpenAQLocation) {
	sort.SliceStable(locations, func(i, j int) bool {
		left, leftOK := locationTime(locations[i])
		right, rightOK := locationTime(locations[j])

		switch {
		case leftOK && rightOK && !left.Equal(right):
			return left.After(right)
		case leftOK != rightOK:
			return leftOK
		default:
			return locations[i].ID < locations[j].ID
		}
	})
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
		slog.Error("openaq probe failed", slog.Any("err", err))
		return http.StatusServiceUnavailable
	}
	defer res.Body.Close()
	return res.StatusCode
}
