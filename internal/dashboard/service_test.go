package dashboard

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"envdash/internal/client"
	"envdash/internal/notification"
	"envdash/internal/registration"
)

type noopNotifier struct{}

func (noopNotifier) Notify(context.Context, notification.Event, string, time.Time)      {}
func (noopNotifier) CheckThresholds(context.Context, string, notification.Measurements) {}

type mockRegistrationRepo struct{ mock.Mock }

func (m *mockRegistrationRepo) Get(ctx context.Context, id string) (registration.Registration, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(registration.Registration), args.Error(1)
}

type mockCountryClient struct{ mock.Mock }

func (m *mockCountryClient) GetByCodes(ctx context.Context, codes ...string) ([]client.Country, error) {
	args := m.Called(ctx, codes)
	return args.Get(0).([]client.Country), args.Error(1)
}

func (m *mockCountryClient) GetByName(ctx context.Context, name string) (client.Country, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(client.Country), args.Error(1)
}

type mockMeteoClient struct{ mock.Mock }

func (m *mockMeteoClient) GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error) {
	args := m.Called(ctx, lat, lon)
	return args.Get(0).([]float64), args.Get(1).([]float64), args.Error(2)
}

type mockOpenAQClient struct{ mock.Mock }

func (m *mockOpenAQClient) GetAirQuality(ctx context.Context, lat, lon float64) (client.OpenAQAirQuality, error) {
	args := m.Called(ctx, lat, lon)
	return args.Get(0).(client.OpenAQAirQuality), args.Error(1)
}

type mockNominatimClient struct{ mock.Mock }

func (m *mockNominatimClient) Search(ctx context.Context, query string) (float64, float64, error) {
	args := m.Called(ctx, query)
	return args.Get(0).(float64), args.Get(1).(float64), args.Error(2)
}

type mockCurrencyClient struct{ mock.Mock }

func (m *mockCurrencyClient) GetRates(ctx context.Context, base string) (client.Currency, error) {
	args := m.Called(ctx, base)
	return args.Get(0).(client.Currency), args.Error(1)
}

func TestDashboardService_GetDashboard_PopulatesFeatures(t *testing.T) {
	country := client.Country{
		CCA2:       "NO",
		LatLng:     []float64{62.0, 10.0},
		Capital:    []string{"Oslo"},
		Population: 5379475,
		Area:       323802.0,
		Currencies: map[string]struct {
			Name   string `json:"name"`
			Symbol string `json:"symbol"`
		}{
			"NOK": {Name: "Norwegian krone", Symbol: "kr"},
		},
	}
	country.Name.Common = "Norway"

	reg := registration.Registration{
		ID:      "reg-1",
		Country: "Norway",
		IsoCode: "NO",
		Features: &registration.Features{
			Temperature:      true,
			Precipitation:    true,
			AirQuality:       true,
			Capital:          true,
			Coordinates:      true,
			Population:       true,
			Area:             true,
			TargetCurrencies: []string{"EUR", "USD"},
		},
	}

	regRepo := new(mockRegistrationRepo)
	regRepo.On("Get", mock.Anything, "reg-1").Return(reg, nil)

	countryClient := new(mockCountryClient)
	countryClient.On("GetByCodes", mock.Anything, mock.Anything).Return([]client.Country{country}, nil)

	meteoClient := new(mockMeteoClient)
	meteoClient.On("GetForecast", mock.Anything, 62.0, 10.0).Return([]float64{1, 3, 5}, []float64{0.2, 0.4, 0.6}, nil)

	nominatimClient := new(mockNominatimClient)
	nominatimClient.On("Search", mock.Anything, "Oslo").Return(59.91, 10.75, nil)

	openAQClient := new(mockOpenAQClient)
	openAQClient.On("GetAirQuality", mock.Anything, 59.91, 10.75).Return(client.OpenAQAirQuality{
		Readings: []client.OpenAQReading{
			{Parameter: "pm25", Value: 12},
			{Parameter: "pm10", Value: 18},
		},
	}, nil)

	currencyClient := new(mockCurrencyClient)
	currencyClient.On("GetRates", mock.Anything, "NOK").Return(client.Currency{Rates: map[string]float64{"EUR": 0.10, "USD": 0.11}}, nil)

	svc := NewService(regRepo, countryClient, meteoClient, openAQClient, nominatimClient, currencyClient, noopNotifier{})

	dashboard, err := svc.GetDashboard(t.Context(), "reg-1")
	require.NoError(t, err)

	countryClient.AssertNumberOfCalls(t, "GetByCodes", 1)
	meteoClient.AssertNumberOfCalls(t, "GetForecast", 1)
	openAQClient.AssertNumberOfCalls(t, "GetAirQuality", 1)
	currencyClient.AssertNumberOfCalls(t, "GetRates", 1)

	require.NotNil(t, dashboard.Features.Capital)
	assert.Equal(t, "Oslo", *dashboard.Features.Capital)
	require.NotNil(t, dashboard.Features.Temperature)
	assert.InDelta(t, 3.0, *dashboard.Features.Temperature, 0.001)
	require.NotNil(t, dashboard.Features.Precipitation)
	assert.InDelta(t, 0.4, *dashboard.Features.Precipitation, 0.001)
	require.NotNil(t, dashboard.Features.AirQuality)
	assert.InDelta(t, 12.0, dashboard.Features.AirQuality.PM25, 0.001)
	assert.InDelta(t, 18.0, dashboard.Features.AirQuality.PM10, 0.001)
	assert.Equal(t, map[string]float64{"EUR": 0.10, "USD": 0.11}, dashboard.Features.TargetCurrencies)
}

func TestDashboardService_GetDashboard_UnknownAirQualityWhenNoUsableReadings(t *testing.T) {
	reg := registration.Registration{
		ID:      "reg-1",
		Country: "Norway",
		IsoCode: "NO",
		Features: &registration.Features{
			AirQuality: true,
		},
	}

	regRepo := new(mockRegistrationRepo)
	regRepo.On("Get", mock.Anything, "reg-1").Return(reg, nil)

	countryClient := new(mockCountryClient)
	countryClient.On("GetByCodes", mock.Anything, mock.Anything).Return([]client.Country{{
		CCA2:   "NO",
		LatLng: []float64{62.0, 10.0},
	}}, nil)

	meteoClient := new(mockMeteoClient)
	nominatimClient := new(mockNominatimClient)
	openAQClient := new(mockOpenAQClient)
	openAQClient.On("GetAirQuality", mock.Anything, 62.0, 10.0).Return(client.OpenAQAirQuality{
		Readings: []client.OpenAQReading{
			{Parameter: "pm25", Value: -9999},
		},
	}, nil)

	currencyClient := new(mockCurrencyClient)

	svc := NewService(regRepo, countryClient, meteoClient, openAQClient, nominatimClient, currencyClient, noopNotifier{})

	dashboard, err := svc.GetDashboard(t.Context(), "reg-1")
	require.NoError(t, err)
	require.NotNil(t, dashboard.Features.AirQuality)
	assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM25)
	assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM10)
	assert.Equal(t, "unknown", dashboard.Features.AirQuality.Level)
}

func TestMeasurementsPreserveZeroAndSkipMissingReadings(t *testing.T) {
	f := Features{
		Temperature: new(0.0),
		AirQuality:  &AirQuality{PM25: 4, PM10: 12},
	}
	require.Equal(t, notification.Measurements{
		notification.FieldTemperature: 0,
		notification.FieldPm25:        4,
		notification.FieldPm10:        12,
	}, f.measurements())
}
