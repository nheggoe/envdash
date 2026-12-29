//go:build integration

package app

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"envdash/internal/client"
	"envdash/internal/config"
	"envdash/internal/dashboard"
	"envdash/internal/httpx"
	"envdash/internal/notification"
	"envdash/internal/registration"
)

const specTimeLayout = "20060102 15:04"

type capturedWebhook struct {
	ID      string             `json:"id"`
	Country string             `json:"country"`
	Event   notification.Event `json:"event"`
	Time    string             `json:"time"`
	Details *struct {
		Field         string  `json:"field"`
		Operator      string  `json:"operator"`
		Threshold     float64 `json:"threshold"`
		MeasuredValue float64 `json:"measuredValue"`
	} `json:"details,omitempty"`
}

type webhookRecorder struct {
	server *httptest.Server
	events chan capturedWebhook
}

func newWebhookRecorder(t *testing.T) *webhookRecorder {
	t.Helper()

	rec := &webhookRecorder{
		events: make(chan capturedWebhook, 64),
	}

	rec.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var payload capturedWebhook
		if err := json.UnmarshalRead(r.Body, &payload); err != nil {
			t.Errorf("decode webhook payload: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		select {
		case rec.events <- payload:
		default:
			t.Errorf("webhook channel is full")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}))

	t.Cleanup(rec.server.Close)

	return rec
}

func (r *webhookRecorder) URL() string {
	return r.server.URL
}

func (r *webhookRecorder) Drain() {
	for {
		select {
		case <-r.events:
		default:
			return
		}
	}
}

func (r *webhookRecorder) Collect(t *testing.T, count int) []capturedWebhook {
	t.Helper()

	deadline := time.After(3 * time.Second)
	events := make([]capturedWebhook, 0, count)

	for len(events) < count {
		select {
		case event := <-r.events:
			events = append(events, event)
		case <-deadline:
			t.Fatalf("timed out waiting for %d webhook events, got %d", count, len(events))
		}
	}

	return events
}

func (r *webhookRecorder) AssertNoEvent(t *testing.T, wait time.Duration) {
	t.Helper()

	select {
	case event := <-r.events:
		t.Fatalf("expected no webhook events, got %+v", event)
	case <-time.After(wait):
	}
}

type countriesStub struct {
	server       *httptest.Server
	records      map[string]client.Country
	lookupStatus int
	probeStatus  int
	lookupCount  atomic.Int32
	probeCount   atomic.Int32
}

func newCountriesStub(t *testing.T, records map[string]client.Country, lookupStatus, probeStatus int) *countriesStub {
	t.Helper()

	stub := &countriesStub{
		records:      records,
		lookupStatus: defaultStatus(lookupStatus),
		probeStatus:  defaultStatus(probeStatus),
	}

	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/v3.1/alpha/"):
			stub.probeCount.Add(1)
			writeStubJSON(w, stub.probeStatus, map[string]any{"status": "ok"})
		case strings.HasPrefix(r.URL.Path, "/v3.1/name/"):
			stub.lookupCount.Add(1)
			if stub.lookupStatus != http.StatusOK {
				w.WriteHeader(stub.lookupStatus)
				return
			}

			name, err := url.PathUnescape(strings.TrimPrefix(r.URL.Path, "/v3.1/name/"))
			if err != nil {
				http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
				return
			}

			countries := make([]client.Country, 0, 1)
			for _, country := range stub.records {
				if strings.EqualFold(country.Name.Common, name) {
					countries = append(countries, country)
					break
				}
			}
			writeStubJSON(w, http.StatusOK, countries)
		case r.URL.Path == "/v3.1/alpha":
			stub.lookupCount.Add(1)
			if stub.lookupStatus != http.StatusOK {
				w.WriteHeader(stub.lookupStatus)
				return
			}

			codes := strings.Split(r.URL.Query().Get("codes"), ",")
			countries := make([]client.Country, 0, len(codes))
			for _, code := range codes {
				if country, ok := stub.records[strings.ToUpper(strings.TrimSpace(code))]; ok {
					countries = append(countries, country)
				}
			}
			writeStubJSON(w, http.StatusOK, countries)
		default:
			http.NotFound(w, r)
		}
	}))

	t.Cleanup(stub.server.Close)

	return stub
}

func (s *countriesStub) URL() string {
	return s.server.URL
}

type meteoStub struct {
	server         *httptest.Server
	temperatures   []float64
	precipitations []float64
	forecastStatus int
	probeStatus    int
	forecastCount  atomic.Int32
	probeCount     atomic.Int32
}

func newMeteoStub(t *testing.T, temperatures, precipitations []float64, forecastStatus, probeStatus int) *meteoStub {
	t.Helper()

	stub := &meteoStub{
		temperatures:   temperatures,
		precipitations: precipitations,
		forecastStatus: defaultStatus(forecastStatus),
		probeStatus:    defaultStatus(probeStatus),
	}

	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/forecast" {
			http.NotFound(w, r)
			return
		}

		if r.URL.Query().Get("hourly") == "temperature_2m" {
			stub.probeCount.Add(1)
			writeStubJSON(w, stub.probeStatus, map[string]any{"status": "ok"})
			return
		}

		stub.forecastCount.Add(1)
		if stub.forecastStatus != http.StatusOK {
			w.WriteHeader(stub.forecastStatus)
			return
		}

		writeStubJSON(w, http.StatusOK, map[string]any{
			"hourly": map[string]any{
				"temperature_2m": stub.temperatures,
				"precipitation":  stub.precipitations,
			},
		})
	}))

	t.Cleanup(stub.server.Close)

	return stub
}

func (s *meteoStub) URL() string {
	return s.server.URL
}

type openAQStubParameter struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type openAQStubSensor struct {
	ID        int                 `json:"id"`
	Name      string              `json:"name"`
	Parameter openAQStubParameter `json:"parameter"`
}

type openAQStubDateTime struct {
	UTC string `json:"utc"`
}

type openAQStubLocation struct {
	ID           int                 `json:"id"`
	Name         string              `json:"name"`
	Sensors      []openAQStubSensor  `json:"sensors"`
	DatetimeLast *openAQStubDateTime `json:"datetimeLast,omitempty"`
}

type openAQStubReading struct {
	SensorsID int     `json:"sensorsId"`
	Value     float64 `json:"value"`
}

type openAQStub struct {
	server          *httptest.Server
	locations       []openAQStubLocation
	readings        map[int][]openAQStubReading
	locationsStatus int
	probeStatus     int
	locationsCount  atomic.Int32
	latestCount     atomic.Int32
	probeCount      atomic.Int32

	mu              sync.Mutex
	lastCoordinates string
}

func newOpenAQStub(t *testing.T, locations []openAQStubLocation, readings map[int][]openAQStubReading, locationsStatus, probeStatus int) *openAQStub {
	t.Helper()

	stub := &openAQStub{
		locations:       locations,
		readings:        readings,
		locationsStatus: defaultStatus(locationsStatus),
		probeStatus:     defaultStatus(probeStatus),
	}

	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v3/locations" && r.URL.Query().Get("limit") == "1":
			stub.probeCount.Add(1)
			writeStubJSON(w, stub.probeStatus, map[string]any{"status": "ok"})

		case r.URL.Path == "/v3/locations":
			stub.locationsCount.Add(1)
			stub.mu.Lock()
			stub.lastCoordinates = r.URL.Query().Get("coordinates")
			stub.mu.Unlock()

			if stub.locationsStatus != http.StatusOK {
				w.WriteHeader(stub.locationsStatus)
				return
			}
			writeStubJSON(w, http.StatusOK, map[string]any{"results": stub.locations})

		case strings.HasPrefix(r.URL.Path, "/v3/locations/") && strings.HasSuffix(r.URL.Path, "/latest"):
			stub.latestCount.Add(1)
			idStr := strings.TrimPrefix(r.URL.Path, "/v3/locations/")
			idStr = strings.TrimSuffix(idStr, "/latest")
			id, err := strconv.Atoi(idStr)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			writeStubJSON(w, http.StatusOK, map[string]any{"results": stub.readings[id]})

		default:
			http.NotFound(w, r)
		}
	}))

	t.Cleanup(stub.server.Close)

	return stub
}

func (s *openAQStub) URL() string {
	return s.server.URL
}

func (s *openAQStub) LastCoordinates() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastCoordinates
}

type nominatimStub struct {
	server      *httptest.Server
	probeStatus int
	probeCount  atomic.Int32
}

func newNominatimStub(t *testing.T, probeStatus int) *nominatimStub {
	t.Helper()

	stub := &nominatimStub{
		probeStatus: defaultStatus(probeStatus),
	}

	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			http.NotFound(w, r)
			return
		}

		stub.probeCount.Add(1)
		if stub.probeStatus != http.StatusOK {
			w.WriteHeader(stub.probeStatus)
			return
		}

		writeStubJSON(w, http.StatusOK, []map[string]string{
			{"lat": "59.91", "lon": "10.75"},
		})
	}))

	t.Cleanup(stub.server.Close)

	return stub
}

func (s *nominatimStub) URL() string {
	return s.server.URL
}

type currencyStub struct {
	server      *httptest.Server
	rates       map[string]float64
	ratesStatus int
	probeStatus int
	ratesCount  atomic.Int32
	probeCount  atomic.Int32
}

func newCurrencyStub(t *testing.T, rates map[string]float64, ratesStatus, probeStatus int) *currencyStub {
	t.Helper()

	stub := &currencyStub{
		rates:       rates,
		ratesStatus: defaultStatus(ratesStatus),
		probeStatus: defaultStatus(probeStatus),
	}

	stub.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/currency/NOK" && r.URL.Query().Get("targets") == "EUR" {
			stub.probeCount.Add(1)
			if stub.probeStatus != http.StatusOK {
				w.WriteHeader(stub.probeStatus)
				return
			}
			writeStubJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			return
		}

		stub.ratesCount.Add(1)
		if stub.ratesStatus != http.StatusOK {
			w.WriteHeader(stub.ratesStatus)
			return
		}

		writeStubJSON(w, http.StatusOK, client.Currency{
			Rates: stub.rates,
		})
	}))

	t.Cleanup(stub.server.Close)

	return stub
}

func (s *currencyStub) URL() string {
	return s.server.URL
}

type specAppOptions struct {
	Prefix string

	Countries       map[string]client.Country
	CountriesStatus int
	CountriesProbe  int

	MeteoTemperatures  []float64
	MeteoPrecipitation []float64
	MeteoStatus        int
	MeteoProbe         int

	OpenAQLocations []openAQStubLocation
	OpenAQReadings  map[int][]openAQStubReading
	OpenAQStatus    int
	OpenAQProbe     int

	CurrencyRates  map[string]float64
	CurrencyStatus int
	CurrencyProbe  int

	NominatimProbe int
}

type specApp struct {
	handler http.Handler
	prefix  string
	apiKey  string

	webhooks  *webhookRecorder
	countries *countriesStub
	meteo     *meteoStub
	openAQ    *openAQStub
	nominatim *nominatimStub
	currency  *currencyStub
}

func newSpecApp(t *testing.T, opts specAppOptions) *specApp {
	t.Helper()

	countriesData := opts.Countries
	if len(countriesData) == 0 {
		countriesData = defaultCountries()
	}

	temps := opts.MeteoTemperatures
	if temps == nil {
		temps = []float64{1, 3, 5}
	}

	precs := opts.MeteoPrecipitation
	if precs == nil {
		precs = []float64{0.25, 0.75}
	}

	openAQLocations := opts.OpenAQLocations
	openAQReadings := opts.OpenAQReadings
	recentUTC := &openAQStubDateTime{UTC: time.Now().UTC().Format(time.RFC3339)}
	if openAQLocations == nil {
		openAQLocations = []openAQStubLocation{
			{ID: 1, Name: "Station A", DatetimeLast: recentUTC, Sensors: []openAQStubSensor{
				{ID: 10, Name: "pm25 µg/m³", Parameter: openAQStubParameter{ID: 2, Name: "pm25"}},
				{ID: 11, Name: "pm10 µg/m³", Parameter: openAQStubParameter{ID: 1, Name: "pm10"}},
			}},
			{ID: 2, Name: "Station B", DatetimeLast: recentUTC, Sensors: []openAQStubSensor{
				{ID: 20, Name: "pm25 µg/m³", Parameter: openAQStubParameter{ID: 2, Name: "pm25"}},
				{ID: 21, Name: "pm10 µg/m³", Parameter: openAQStubParameter{ID: 1, Name: "pm10"}},
			}},
		}
		openAQReadings = map[int][]openAQStubReading{
			1: {{SensorsID: 10, Value: 10}, {SensorsID: 11, Value: 20}},
			2: {{SensorsID: 20, Value: 14}, {SensorsID: 21, Value: 16}},
		}
	}

	currencyRates := opts.CurrencyRates
	if currencyRates == nil {
		currencyRates = map[string]float64{
			"EUR": 0.10,
			"USD": 0.11,
		}
	}

	countries := newCountriesStub(t, countriesData, opts.CountriesStatus, opts.CountriesProbe)
	meteo := newMeteoStub(t, temps, precs, opts.MeteoStatus, opts.MeteoProbe)
	openAQ := newOpenAQStub(t, openAQLocations, openAQReadings, opts.OpenAQStatus, opts.OpenAQProbe)
	nominatim := newNominatimStub(t, opts.NominatimProbe)
	currency := newCurrencyStub(t, currencyRates, opts.CurrencyStatus, opts.CurrencyProbe)
	webhooks := newWebhookRecorder(t)
	fs := setupFirestoreEmulator(t)

	prefix := opts.Prefix
	if prefix == "" {
		prefix = "/envdash/v1"
	}

	httpx.SetPrettyPrint(false)

	application := New(config.ClientConfig{
		CountryAPIURL:   countries.URL(),
		OpenMeteoAPIURL: meteo.URL(),
		OpenAQAPIURL:    openAQ.URL(),
		OpenAQAPIKey:    "integration-test-key",
		NominatimAPIURL: nominatim.URL(),
		CurrencyAPIURL:  currency.URL(),
	}, fs)
	handler := application.Handler(config.RouterConfig{Prefix: prefix})

	app := &specApp{
		handler: handler,
		prefix:  prefix,

		webhooks:  webhooks,
		countries: countries,
		meteo:     meteo,
		openAQ:    openAQ,
		nominatim: nominatim,
		currency:  currency,
	}
	rec := app.Request(t, http.MethodPost, "/auth/", `{"name":"integration","email":"test@example.com"}`)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var created struct {
		Key string `json:"key"`
	}
	require.NoError(t, json.UnmarshalRead(rec.Body, &created))
	require.NotEmpty(t, created.Key)
	app.apiKey = created.Key
	return app
}

func (a *specApp) Request(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, a.prefix+path, strings.NewReader(body))
	if a.apiKey != "" {
		req.Header.Set("X-API-Key", a.apiKey)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a *specApp) CreateRegistration(t *testing.T, body string) registration.Registration {
	t.Helper()

	rec := a.Request(t, http.MethodPost, "/registrations/", body)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var registration registration.Registration
	require.NoError(t, json.UnmarshalRead(rec.Body, &registration))

	return registration
}

func (a *specApp) CreateNotification(t *testing.T, body string) string {
	t.Helper()

	rec := a.Request(t, http.MethodPost, "/notifications/", body)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var notificationResponse struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.UnmarshalRead(rec.Body, &notificationResponse))
	require.NotEmpty(t, notificationResponse.ID)

	return notificationResponse.ID
}

func TestSpecIntegration_Registrations_HeadAndJSONErrors(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})
	app.CreateRegistration(t, `{"country":"Norway","isoCode":"NO","features":{"capital":true}}`)

	head := app.Request(t, http.MethodHead, "/registrations/", "")
	assert.Equal(t, http.StatusOK, head.Code)
	assert.Empty(t, head.Body.String())

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{
			name:   "post missing country and isoCode",
			method: http.MethodPost,
			path:   "/registrations/",
			body:   `{"features":{"temperature":true}}`,
			status: http.StatusBadRequest,
		},
		{
			name:   "get missing registration",
			method: http.MethodGet,
			path:   "/registrations/missing-id",
			status: http.StatusNotFound,
		},
		{
			name:   "patch collection is not allowed",
			method: http.MethodPatch,
			path:   "/registrations/",
			body:   `{"country":"Norway"}`,
			status: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := app.Request(t, tt.method, tt.path, tt.body)
			assertJSONErrorResponse(t, rec, tt.status)
		})
	}
}

func TestSpecIntegration_Dashboard_AggregatesDataAndCachesUpstreamResponses(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})

	reg := app.CreateRegistration(t, `{
		"country":"Norway",
		"isoCode":"NO",
		"features":{
			"temperature":true,
			"precipitation":true,
			"airQuality":true,
			"capital":true,
			"coordinates":true,
			"population":true,
			"area":true,
			"targetCurrencies":["EUR","USD"]
		}
	}`)

	beforeCountries := app.countries.lookupCount.Load()
	beforeMeteo := app.meteo.forecastCount.Load()
	beforeOpenAQ := app.openAQ.locationsCount.Load()
	beforeCurrency := app.currency.ratesCount.Load()

	rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var dashboard dashboard.Dashboard
	require.NoError(t, json.UnmarshalRead(rec.Body, &dashboard))

	assert.Equal(t, "Norway", dashboard.Country)
	assert.Equal(t, "NO", dashboard.IsoCode)
	require.NotNil(t, dashboard.Features.Temperature)
	assert.InDelta(t, 3.0, *dashboard.Features.Temperature, 0.001)
	require.NotNil(t, dashboard.Features.Precipitation)
	assert.InDelta(t, 0.5, *dashboard.Features.Precipitation, 0.001)
	require.NotNil(t, dashboard.Features.AirQuality)
	assert.InDelta(t, 12.0, dashboard.Features.AirQuality.PM25, 0.001)
	assert.InDelta(t, 18.0, dashboard.Features.AirQuality.PM10, 0.001)
	assert.Equal(t, "Good", dashboard.Features.AirQuality.Level)
	require.NotNil(t, dashboard.Features.Capital)
	assert.Equal(t, "Oslo", *dashboard.Features.Capital)
	require.NotNil(t, dashboard.Features.Coordinates)
	assert.InDelta(t, 62.0, dashboard.Features.Coordinates.Latitude, 0.001)
	assert.InDelta(t, 10.0, dashboard.Features.Coordinates.Longitude, 0.001)
	require.NotNil(t, dashboard.Features.Population)
	assert.Equal(t, 5379475, *dashboard.Features.Population)
	require.NotNil(t, dashboard.Features.Area)
	assert.InDelta(t, 323802.0, *dashboard.Features.Area, 0.001)
	assert.Equal(t, map[string]float64{"EUR": 0.10, "USD": 0.11}, dashboard.Features.TargetCurrencies)
	assertFormattedTime(t, dashboard.LastRetrieval)

	// Registration creation already resolved the ISO code, so the country lookup
	// is warm before the first dashboard request.
	assert.Equal(t, beforeCountries, app.countries.lookupCount.Load())
	assert.Equal(t, beforeMeteo+1, app.meteo.forecastCount.Load())
	assert.Equal(t, beforeOpenAQ+1, app.openAQ.locationsCount.Load())
	assert.Equal(t, beforeCurrency+1, app.currency.ratesCount.Load())

	assert.Contains(t, app.openAQ.LastCoordinates(), "59.91")
	assert.Contains(t, app.openAQ.LastCoordinates(), "10.75")

	rec = app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	assert.Equal(t, beforeCountries, app.countries.lookupCount.Load())
	assert.Equal(t, beforeMeteo+1, app.meteo.forecastCount.Load())
	assert.Equal(t, beforeOpenAQ+1, app.openAQ.locationsCount.Load())
	assert.Equal(t, beforeCurrency+1, app.currency.ratesCount.Load())
}

func TestSpecIntegration_Dashboard_WorksWhenRegistrationUsesCountryOrIsoCodeOnly(t *testing.T) {
	t.Run("country only registration still resolves dashboard", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{})
		reg := app.CreateRegistration(t, `{
			"country":"Norway",
			"features":{"capital":true,"coordinates":true}
		}`)

		rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var dashboard dashboard.Dashboard
		require.NoError(t, json.UnmarshalRead(rec.Body, &dashboard))
		assert.Equal(t, "Norway", dashboard.Country)
		assert.Equal(t, "NO", dashboard.IsoCode)
	})

	t.Run("isoCode only registration still resolves country name", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{})
		reg := app.CreateRegistration(t, `{
			"isoCode":"NO",
			"features":{"capital":true,"coordinates":true}
		}`)

		rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var dashboard dashboard.Dashboard
		require.NoError(t, json.UnmarshalRead(rec.Body, &dashboard))
		assert.Equal(t, "Norway", dashboard.Country)
		assert.Equal(t, "NO", dashboard.IsoCode)
	})
}

func TestSpecIntegration_Dashboard_NoStationsAndPartialFailures(t *testing.T) {
	t.Run("no OpenAQ stations returns unknown air quality", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{
			OpenAQLocations: []openAQStubLocation{},
			OpenAQReadings:  map[int][]openAQStubReading{},
		})

		reg := app.CreateRegistration(t, `{
			"country":"Norway",
			"isoCode":"NO",
			"features":{"airQuality":true}
		}`)

		rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var dashboard dashboard.Dashboard
		require.NoError(t, json.UnmarshalRead(rec.Body, &dashboard))
		require.NotNil(t, dashboard.Features.AirQuality)
		assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM25)
		assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM10)
		assert.Equal(t, "unknown", dashboard.Features.AirQuality.Level)
	})

	t.Run("partial upstream failure still returns available fields", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{
			MeteoStatus: http.StatusServiceUnavailable,
		})

		reg := app.CreateRegistration(t, `{
			"country":"Norway",
			"isoCode":"NO",
			"features":{
				"temperature":true,
				"precipitation":true,
				"capital":true,
				"population":true
			}
		}`)

		rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var raw map[string]any
		require.NoError(t, json.UnmarshalRead(rec.Body, &raw))

		features, ok := raw["features"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "Oslo", features["capital"])
		assert.Equal(t, 5379475.0, features["population"])
		assert.NotContains(t, features, "temperature")
		assert.NotContains(t, features, "precipitation")
	})
}

func TestSpecIntegration_Notifications_ThresholdValidationAndDisabledFields(t *testing.T) {
	t.Run("threshold notifications require threshold details", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{})

		rec := app.Request(t, http.MethodPost, "/notifications/", fmt.Sprintf(`{
			"url":%q,
			"country":"NO",
			"event":"THRESHOLD"
		}`, app.webhooks.URL()))

		assertJSONErrorResponse(t, rec, http.StatusBadRequest)
	})

	t.Run("disabled fields never fire threshold webhooks", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{})

		app.CreateNotification(t, fmt.Sprintf(`{
			"url":%q,
			"country":"NO",
			"event":"THRESHOLD",
			"threshold":{
				"field":"temperature",
				"operator":">",
				"value":0
			}
		}`, app.webhooks.URL()))

		reg := app.CreateRegistration(t, `{
			"country":"Norway",
			"isoCode":"NO",
			"features":{"capital":true}
		}`)

		app.webhooks.Drain()
		rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		app.webhooks.AssertNoEvent(t, 300*time.Millisecond)
	})
}

func TestSpecIntegration_Notifications_LifecyclePayloads(t *testing.T) {
	app := newSpecApp(t, specAppOptions{})

	registerID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"NO",
		"event":"REGISTER"
	}`, app.webhooks.URL()))
	changeID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"SE",
		"event":"CHANGE"
	}`, app.webhooks.URL()))
	deleteID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"SE",
		"event":"DELETE"
	}`, app.webhooks.URL()))
	invokeID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"SE",
		"event":"INVOKE"
	}`, app.webhooks.URL()))

	app.webhooks.Drain()
	reg := app.CreateRegistration(t, `{
		"country":"Norway",
		"isoCode":"NO",
		"features":{"capital":true}
	}`)

	registerEvents := app.webhooks.Collect(t, 1)
	assertLifecycleWebhook(t, registerEvents[0], registerID, "NO", notification.EventRegister)

	put := app.Request(t, http.MethodPut, "/registrations/"+reg.ID, `{
		"country":"Sweden",
		"isoCode":"SE",
		"features":{"capital":true}
	}`)
	require.Equal(t, http.StatusOK, put.Code, put.Body.String())

	changeEvents := app.webhooks.Collect(t, 1)
	assertLifecycleWebhook(t, changeEvents[0], changeID, "SE", notification.EventChange)

	getDashboard := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
	require.Equal(t, http.StatusOK, getDashboard.Code, getDashboard.Body.String())

	invokeEvents := app.webhooks.Collect(t, 1)
	assertLifecycleWebhook(t, invokeEvents[0], invokeID, "SE", notification.EventInvoke)

	del := app.Request(t, http.MethodDelete, "/registrations/"+reg.ID, "")
	require.Equal(t, http.StatusNoContent, del.Code, del.Body.String())

	deleteEvents := app.webhooks.Collect(t, 1)
	assertLifecycleWebhook(t, deleteEvents[0], deleteID, "SE", notification.EventDelete)
}

func TestSpecIntegration_Notifications_ThresholdPayloadsArePerMatchingWebhook(t *testing.T) {
	recentUTC := &openAQStubDateTime{UTC: time.Now().UTC().Format(time.RFC3339)}
	app := newSpecApp(t, specAppOptions{
		OpenAQLocations: []openAQStubLocation{
			{ID: 1, Name: "Station A", DatetimeLast: recentUTC, Sensors: []openAQStubSensor{
				{ID: 10, Name: "pm25 µg/m³", Parameter: openAQStubParameter{ID: 2, Name: "pm25"}},
				{ID: 11, Name: "pm10 µg/m³", Parameter: openAQStubParameter{ID: 1, Name: "pm10"}},
			}},
			{ID: 2, Name: "Station B", DatetimeLast: recentUTC, Sensors: []openAQStubSensor{
				{ID: 20, Name: "pm25 µg/m³", Parameter: openAQStubParameter{ID: 2, Name: "pm25"}},
				{ID: 21, Name: "pm10 µg/m³", Parameter: openAQStubParameter{ID: 1, Name: "pm10"}},
			}},
		},
		OpenAQReadings: map[int][]openAQStubReading{
			1: {{SensorsID: 10, Value: 36}, {SensorsID: 11, Value: 18}},
			2: {{SensorsID: 20, Value: 44}, {SensorsID: 21, Value: 22}},
		},
	})

	firstID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"NO",
		"event":"THRESHOLD",
		"threshold":{
			"field":"pm25",
			"operator":">",
			"value":30
		}
	}`, app.webhooks.URL()))
	secondID := app.CreateNotification(t, fmt.Sprintf(`{
		"url":%q,
		"country":"NO",
		"event":"THRESHOLD",
		"threshold":{
			"field":"pm25",
			"operator":">",
			"value":35
		}
	}`, app.webhooks.URL()))

	reg := app.CreateRegistration(t, `{
		"country":"Norway",
		"isoCode":"NO",
		"features":{"airQuality":true}
	}`)

	app.webhooks.Drain()
	rec := app.Request(t, http.MethodGet, "/dashboards/"+reg.ID, "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	events := app.webhooks.Collect(t, 2)
	app.webhooks.AssertNoEvent(t, 300*time.Millisecond)

	gotIDs := []string{events[0].ID, events[1].ID}
	assert.ElementsMatch(t, []string{firstID, secondID}, gotIDs)

	for _, event := range events {
		assert.Equal(t, notification.EventThreshold, event.Event)
		assert.Equal(t, "NO", event.Country)
		assertFormattedTime(t, event.Time)
		require.NotNil(t, event.Details)
		assert.Equal(t, "pm25", event.Details.Field)
		assert.Equal(t, ">", event.Details.Operator)
		assert.InDelta(t, 40.0, event.Details.MeasuredValue, 0.001)
	}
}

func TestSpecIntegration_Status_ReportsUpstreamCodesAndMetadata(t *testing.T) {
	t.Run("healthy dependencies expose expected metadata", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{})

		app.CreateNotification(t, fmt.Sprintf(`{"url":%q,"event":"REGISTER"}`, app.webhooks.URL()))
		app.CreateNotification(t, fmt.Sprintf(`{"url":%q,"event":"INVOKE"}`, app.webhooks.URL()))

		rec := app.Request(t, http.MethodGet, "/status/", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var payload struct {
			CountriesAPI   int    `json:"countries_api"`
			MeteoAPI       int    `json:"meteo_api"`
			OpenAQAPI      int    `json:"openaq_api"`
			NominatimAPI   int    `json:"nominatim_api"`
			CurrencyAPI    int    `json:"currency_api"`
			NotificationDB int    `json:"notification_db"`
			Webhooks       int    `json:"webhooks"`
			Version        string `json:"version"`
			Uptime         int64  `json:"uptime"`
		}
		require.NoError(t, json.UnmarshalRead(rec.Body, &payload))

		assert.Equal(t, http.StatusOK, payload.CountriesAPI)
		assert.Equal(t, http.StatusOK, payload.MeteoAPI)
		assert.Equal(t, http.StatusOK, payload.OpenAQAPI)
		assert.Equal(t, http.StatusOK, payload.NominatimAPI)
		assert.Equal(t, http.StatusOK, payload.CurrencyAPI)
		assert.Equal(t, http.StatusOK, payload.NotificationDB)
		assert.Equal(t, 2, payload.Webhooks)
		assert.Equal(t, "v1", payload.Version)
		assert.GreaterOrEqual(t, payload.Uptime, int64(0))
		assert.Less(t, payload.Uptime, int64(60))
	})

	t.Run("status reflects upstream response codes instead of collapsing to 500", func(t *testing.T) {
		app := newSpecApp(t, specAppOptions{
			MeteoProbe: http.StatusServiceUnavailable,
		})

		rec := app.Request(t, http.MethodGet, "/status/", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

		var payload struct {
			MeteoAPI int `json:"meteo_api"`
		}
		require.NoError(t, json.UnmarshalRead(rec.Body, &payload))
		assert.Equal(t, http.StatusServiceUnavailable, payload.MeteoAPI)
	})
}

func assertLifecycleWebhook(t *testing.T, event capturedWebhook, id, country string, wantEvent notification.Event) {
	t.Helper()

	assert.Equal(t, id, event.ID)
	assert.Equal(t, country, event.Country)
	assert.Equal(t, wantEvent, event.Event)
	assertFormattedTime(t, event.Time)
	assert.Nil(t, event.Details)
}

func assertJSONErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) httpx.APIError {
	t.Helper()

	require.Equal(t, wantStatus, rec.Code, rec.Body.String())
	require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var apiErr httpx.APIError
	require.NoError(t, json.UnmarshalRead(rec.Body, &apiErr))
	assert.Equal(t, wantStatus, apiErr.Status)
	assert.Equal(t, http.StatusText(wantStatus), apiErr.Error)

	return apiErr
}

func assertFormattedTime(t *testing.T, value string) {
	t.Helper()

	parsed, err := time.ParseInLocation(specTimeLayout, value, time.Now().Location())
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now(), parsed, 2*time.Minute)
}

func defaultCountries() map[string]client.Country {
	return map[string]client.Country{
		"NO": newCountry("NO", "Norway", []string{"Oslo", "Bergen"}, 62.0, 10.0, 5379475, 323802.0, "NOK", "Norwegian krone", "kr"),
		"SE": newCountry("SE", "Sweden", []string{"Stockholm"}, 62.0, 15.0, 10353442, 450295.0, "SEK", "Swedish krona", "kr"),
	}
}

func newCountry(code, name string, capital []string, lat, lon float64, population int, area float64, currencyCode, currencyName, symbol string) client.Country {
	country := client.Country{
		CCA2:       code,
		LatLng:     []float64{lat, lon},
		Capital:    capital,
		Population: population,
		Area:       area,
		Currencies: map[string]struct {
			Name   string `json:"name"`
			Symbol string `json:"symbol"`
		}{
			currencyCode: {
				Name:   currencyName,
				Symbol: symbol,
			},
		},
	}

	country.Name.Common = name

	return country
}

func defaultStatus(status int) int {
	if status == 0 {
		return http.StatusOK
	}
	return status
}

func writeStubJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if status != http.StatusOK {
		return
	}
	_ = json.MarshalWrite(w, data)
}
