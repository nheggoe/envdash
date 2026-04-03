package service

import (
	"context"
	"envdash/internal/model"
	"envdash/internal/repo"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ repo.RegistrationRepo = (*dashboardRegistrationRepoStub)(nil)

type dashboardRegistrationRepoStub struct {
	reg model.Registration
	err error
}

func (r *dashboardRegistrationRepoStub) Create(context.Context, model.Registration) (string, error) {
	return "", nil
}

func (r *dashboardRegistrationRepoStub) Get(context.Context, string) (model.Registration, error) {
	if r.err != nil {
		return model.Registration{}, r.err
	}
	return r.reg, nil
}

func (r *dashboardRegistrationRepoStub) GetAll(context.Context) ([]model.Registration, error) {
	return nil, nil
}

func (r *dashboardRegistrationRepoStub) Set(context.Context, string, model.Registration) error {
	return nil
}

func (r *dashboardRegistrationRepoStub) Update(context.Context, string, map[string]any) error {
	return nil
}

func (r *dashboardRegistrationRepoStub) Delete(context.Context, string) error {
	return nil
}

func (r *dashboardRegistrationRepoStub) DeleteMany(context.Context, []string) error {
	return nil
}

var _ repo.RegistrationRepo = (*dashboardRegistrationRepoStub)(nil)

type dashboardCountryClientStub struct {
	country model.Country
	calls   int
}

func (c *dashboardCountryClientStub) GetByCode(context.Context, string) (model.Country, error) {
	c.calls++
	return c.country, nil
}

func (c *dashboardCountryClientStub) GetByName(context.Context, string) (model.Country, error) {
	return c.country, nil
}

func (c *dashboardCountryClientStub) GetByCodeBatch(context.Context, ...string) ([]model.Country, error) {
	return []model.Country{c.country}, nil
}

func (c *dashboardCountryClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type dashboardMeteoClientStub struct {
	temps []float64
	precs []float64
	calls int
}

func (c *dashboardMeteoClientStub) GetForecast(context.Context, float64, float64) ([]float64, []float64, error) {
	c.calls++
	return c.temps, c.precs, nil
}

func (c *dashboardMeteoClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type dashboardOpenAQClientStub struct {
	pm25  float64
	pm10  float64
	calls int
}

func (c *dashboardOpenAQClientStub) GetAirQuality(context.Context, float64, float64) (float64, float64, error) {
	c.calls++
	return c.pm25, c.pm10, nil
}

func (c *dashboardOpenAQClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type dashboardCurrencyClientStub struct {
	rates map[string]float64
	calls int
}

func (c *dashboardCurrencyClientStub) GetRates(context.Context, string, ...string) (model.Currency, error) {
	c.calls++
	return model.Currency{Base: "NOK", Rates: c.rates}, nil
}

func (c *dashboardCurrencyClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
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

	regRepo := &dashboardRegistrationRepoStub{
		reg: model.Registration{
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
		},
	}
	countryClient := &dashboardCountryClientStub{country: country}
	meteoClient := &dashboardMeteoClientStub{temps: []float64{1, 3, 5}, precs: []float64{0.2, 0.4, 0.6}}
	openAQClient := &dashboardOpenAQClientStub{pm25: 12, pm10: 18}
	currencyClient := &dashboardCurrencyClientStub{rates: map[string]float64{"EUR": 0.10, "USD": 0.11}}

	svc := NewDashboardService(regRepo, countryClient, meteoClient, openAQClient, currencyClient, NoopNotifier())

	dashboard, err := svc.GetDashboard(t.Context(), "reg-1")
	require.NoError(t, err)

	assert.Equal(t, 1, countryClient.calls)
	assert.Equal(t, 1, meteoClient.calls)
	assert.Equal(t, 1, openAQClient.calls)
	assert.Equal(t, 1, currencyClient.calls)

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
