package service

import (
	"context"
	"envdash/internal/client"
	"envdash/internal/model"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockRegistrationRepo struct{ mock.Mock }

func (m *mockRegistrationRepo) Create(ctx context.Context, reg model.Registration) (string, error) {
	args := m.Called(ctx, reg)
	return args.String(0), args.Error(1)
}

func (m *mockRegistrationRepo) Get(ctx context.Context, id string) (model.Registration, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.Registration), args.Error(1)
}

func (m *mockRegistrationRepo) GetAll(ctx context.Context) ([]model.Registration, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.Registration), args.Error(1)
}

func (m *mockRegistrationRepo) Set(ctx context.Context, id string, reg model.Registration) error {
	return m.Called(ctx, id, reg).Error(0)
}

func (m *mockRegistrationRepo) Update(ctx context.Context, id string, fields map[string]any) error {
	return m.Called(ctx, id, fields).Error(0)
}

func (m *mockRegistrationRepo) Delete(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRegistrationRepo) DeleteMany(ctx context.Context, ids []string) error {
	return m.Called(ctx, ids).Error(0)
}

type mockCountryClient struct{ mock.Mock }

func (m *mockCountryClient) GetByCodes(ctx context.Context, codes ...string) ([]model.Country, error) {
	args := m.Called(ctx, codes)
	return args.Get(0).([]model.Country), args.Error(1)
}

func (m *mockCountryClient) GetByName(ctx context.Context, name string) (model.Country, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(model.Country), args.Error(1)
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

func (m *mockCurrencyClient) GetRates(ctx context.Context, base string) (model.Currency, error) {
	args := m.Called(ctx, base)
	return args.Get(0).(model.Currency), args.Error(1)
}

func TestDashboardService_GetDashboard_PopulatesFeatures(t *testing.T) {
	country := model.Country{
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

	reg := model.Registration{
		ID:      "reg-1",
		Country: "Norway",
		IsoCode: "NO",
		Features: &model.Features{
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
	countryClient.On("GetByCodes", mock.Anything, mock.Anything).Return([]model.Country{country}, nil)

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
	currencyClient.On("GetRates", mock.Anything, "NOK").Return(model.Currency{Rates: map[string]float64{"EUR": 0.10, "USD": 0.11}}, nil)

	svc := NewDashboardService(regRepo, countryClient, meteoClient, openAQClient, nominatimClient, currencyClient, NoopNotifier())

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
	reg := model.Registration{
		ID:      "reg-1",
		Country: "Norway",
		IsoCode: "NO",
		Features: &model.Features{
			AirQuality: true,
		},
	}

	regRepo := new(mockRegistrationRepo)
	regRepo.On("Get", mock.Anything, "reg-1").Return(reg, nil)

	countryClient := new(mockCountryClient)
	countryClient.On("GetByCodes", mock.Anything, mock.Anything).Return([]model.Country{{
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

	svc := NewDashboardService(regRepo, countryClient, meteoClient, openAQClient, nominatimClient, currencyClient, NoopNotifier())

	dashboard, err := svc.GetDashboard(t.Context(), "reg-1")
	require.NoError(t, err)
	require.NotNil(t, dashboard.Features.AirQuality)
	assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM25)
	assert.Equal(t, -1.0, dashboard.Features.AirQuality.PM10)
	assert.Equal(t, "unknown", dashboard.Features.AirQuality.Level)
}
