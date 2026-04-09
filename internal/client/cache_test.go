package client

import (
	"context"
	"envdash/internal/model"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type cacheRepoStub struct {
	data map[string]cachedItem
}

func (c *cacheRepoStub) Purge(_ context.Context) error {
	return nil
}

type cachedItem struct {
	data      []byte
	expiresAt time.Time
}

func newCacheRepoStub() *cacheRepoStub {
	return &cacheRepoStub{data: map[string]cachedItem{}}
}

func (c *cacheRepoStub) SetCache(_ context.Context, key string, data []byte, ttl time.Duration) error {
	copied := append([]byte(nil), data...)
	c.data[key] = cachedItem{
		data:      copied,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

func (c *cacheRepoStub) GetCache(_ context.Context, key string) ([]byte, bool, error) {
	item, ok := c.data[key]
	if !ok {
		return nil, false, nil
	}
	if time.Now().After(item.expiresAt) {
		delete(c.data, key)
		return nil, false, nil
	}
	return append([]byte(nil), item.data...), true, nil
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

func (m *mockOpenAQClient) GetLocations(ctx context.Context, isoCode string) ([]OpenAQLocation, error) {
	args := m.Called(ctx, isoCode)
	return args.Get(0).([]OpenAQLocation), args.Error(1)
}

func (m *mockOpenAQClient) GetLatest(ctx context.Context, locationID int) ([]OpenAQLatestReading, error) {
	args := m.Called(ctx, locationID)
	return args.Get(0).([]OpenAQLatestReading), args.Error(1)
}

type mockCurrencyClient struct{ mock.Mock }

func (m *mockCurrencyClient) GetRates(ctx context.Context, base string) (model.Currency, error) {
	args := m.Called(ctx, base)
	return args.Get(0).(model.Currency), args.Error(1)
}

func TestCachedCountryClient_GetByCode_CachesResponses(t *testing.T) {
	cache := newCacheRepoStub()
	country := model.Country{CCA2: "NO"}
	country.Name.Common = "Norway"

	next := new(mockCountryClient)
	next.On("GetByCodes", mock.Anything, mock.Anything).Return([]model.Country{country}, nil)
	client := NewCachedCountryClient(next, cache)

	first, err := client.GetByCode(t.Context(), "no")
	require.NoError(t, err)
	second, err := client.GetByCode(t.Context(), "NO")
	require.NoError(t, err)

	assert.Equal(t, country, first)
	assert.Equal(t, country, second)
	next.AssertNumberOfCalls(t, "GetByCodes", 1)
}

func TestCachedMeteoClient_GetForecast_CachesByCoordinates(t *testing.T) {
	cache := newCacheRepoStub()

	next := new(mockMeteoClient)
	next.On("GetForecast", mock.Anything, mock.Anything, mock.Anything).
		Return([]float64{1, 2, 3}, []float64{0.1, 0.2, 0.3}, nil)
	client := NewCachedMeteoClient(next, cache)

	temps1, precs1, err := client.GetForecast(t.Context(), 62, 10)
	require.NoError(t, err)
	temps2, precs2, err := client.GetForecast(t.Context(), 62.00001, 10.00001)
	require.NoError(t, err)

	assert.Equal(t, []float64{1, 2, 3}, temps1)
	assert.Equal(t, []float64{0.1, 0.2, 0.3}, precs1)
	assert.Equal(t, temps1, temps2)
	assert.Equal(t, precs1, precs2)
	next.AssertNumberOfCalls(t, "GetForecast", 1)
}

func TestCachedOpenAQClient_GetLocations_DoesNotCacheErrors(t *testing.T) {
	cache := newCacheRepoStub()
	expectedLocations := []OpenAQLocation{
		{ID: 1, Name: "Station A", Sensors: []OpenAQSensor{{ID: 10, Parameter: OpenAQParameter{ID: 2, Name: "pm25"}}}},
	}

	next := new(mockOpenAQClient)
	next.On("GetLocations", mock.Anything, "NO").
		Return([]OpenAQLocation(nil), fmt.Errorf("upstream down")).Once()
	next.On("GetLocations", mock.Anything, "NO").
		Return(expectedLocations, nil).Once()
	client := NewCachedOpenAQClient(next, cache)

	_, err := client.GetLocations(t.Context(), "NO")
	require.Error(t, err)

	locations, err := client.GetLocations(t.Context(), "NO")
	require.NoError(t, err)

	next.AssertNumberOfCalls(t, "GetLocations", 2)
	assert.Equal(t, expectedLocations, locations)
}

func TestCachedCurrencyClient_GetRates_NormalizesBaseForCacheKey(t *testing.T) {
	cache := newCacheRepoStub()
	response := model.Currency{Rates: map[string]float64{"EUR": 0.1, "USD": 0.2}}

	next := new(mockCurrencyClient)
	next.On("GetRates", mock.Anything, "NOK").Return(response, nil)
	client := NewCachedCurrencyClient(next, cache)

	first, err := client.GetRates(t.Context(), "nok")
	require.NoError(t, err)
	second, err := client.GetRates(t.Context(), "NOK")
	require.NoError(t, err)

	assert.Equal(t, first, second)
	next.AssertNumberOfCalls(t, "GetRates", 1)
}

func TestCachedCurrencyClient_GetRates_SeparatesDifferentBases(t *testing.T) {
	cache := newCacheRepoStub()

	next := new(mockCurrencyClient)
	next.On("GetRates", mock.Anything, "NOK").Return(model.Currency{Rates: map[string]float64{"EUR": 0.1}}, nil)
	next.On("GetRates", mock.Anything, "SEK").Return(model.Currency{Rates: map[string]float64{"EUR": 0.09}}, nil)
	client := NewCachedCurrencyClient(next, cache)

	_, err := client.GetRates(t.Context(), "NOK")
	require.NoError(t, err)

	resp, err := client.GetRates(t.Context(), "SEK")
	require.NoError(t, err)

	next.AssertNumberOfCalls(t, "GetRates", 2)
	assert.Equal(t, map[string]float64{"EUR": 0.09}, resp.Rates)
}
