package client

import (
	"context"
	"envdash/internal/model"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cacheRepoStub struct {
	data map[string]cachedItem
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

type cachedCountryClientStub struct {
	country   model.Country
	codeCalls int
	nameCalls int
}

func (c *cachedCountryClientStub) GetByCode(context.Context, string) (model.Country, error) {
	c.codeCalls++
	return c.country, nil
}

func (c *cachedCountryClientStub) GetByName(context.Context, string) (model.Country, error) {
	c.nameCalls++
	return c.country, nil
}

func (c *cachedCountryClientStub) GetByCodeBatch(context.Context, ...string) ([]model.Country, error) {
	return []model.Country{c.country}, nil
}

func (c *cachedCountryClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type cachedMeteoClientStub struct {
	temps []float64
	precs []float64
	calls int
}

func (c *cachedMeteoClientStub) GetForecast(context.Context, float64, float64) ([]float64, []float64, error) {
	c.calls++
	return c.temps, c.precs, nil
}

func (c *cachedMeteoClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type airQualityResult struct {
	pm25 float64
	pm10 float64
	err  error
}

type cachedOpenAQClientStub struct {
	results []airQualityResult
	calls   int
}

func (c *cachedOpenAQClientStub) GetAirQuality(context.Context, float64, float64) (float64, float64, error) {
	if c.calls >= len(c.results) {
		return -1, -1, fmt.Errorf("unexpected call %d", c.calls+1)
	}
	result := c.results[c.calls]
	c.calls++
	return result.pm25, result.pm10, result.err
}

func (c *cachedOpenAQClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

type cachedCurrencyClientStub struct {
	response    model.Currency
	calls       int
	callTargets [][]string
}

func (c *cachedCurrencyClientStub) GetRates(_ context.Context, base string, targets ...string) (model.Currency, error) {
	c.calls++
	recorded := append([]string{base}, targets...)
	c.callTargets = append(c.callTargets, recorded)
	return c.response, nil
}

func (c *cachedCurrencyClientStub) Probe(context.Context) (int, error) {
	return http.StatusOK, nil
}

func TestCachedCountryClient_GetByCode_CachesResponses(t *testing.T) {
	cache := newCacheRepoStub()
	country := model.Country{CCA2: "NO"}
	country.Name.Common = "Norway"

	next := &cachedCountryClientStub{country: country}
	client := NewCachedCountryClient(next, cache)

	first, err := client.GetByCode(t.Context(), "no")
	require.NoError(t, err)
	second, err := client.GetByCode(t.Context(), "NO")
	require.NoError(t, err)

	assert.Equal(t, country, first)
	assert.Equal(t, country, second)
	assert.Equal(t, 1, next.codeCalls)
}

func TestCachedMeteoClient_GetForecast_CachesByCoordinates(t *testing.T) {
	cache := newCacheRepoStub()
	next := &cachedMeteoClientStub{
		temps: []float64{1, 2, 3},
		precs: []float64{0.1, 0.2, 0.3},
	}
	client := NewCachedMeteoClient(next, cache)

	temps1, precs1, err := client.GetForecast(t.Context(), 62, 10)
	require.NoError(t, err)
	temps2, precs2, err := client.GetForecast(t.Context(), 62.00001, 10.00001)
	require.NoError(t, err)

	assert.Equal(t, []float64{1, 2, 3}, temps1)
	assert.Equal(t, []float64{0.1, 0.2, 0.3}, precs1)
	assert.Equal(t, temps1, temps2)
	assert.Equal(t, precs1, precs2)
	assert.Equal(t, 1, next.calls)
}

func TestCachedOpenAQClient_GetAirQuality_DoesNotCacheErrors(t *testing.T) {
	cache := newCacheRepoStub()
	next := &cachedOpenAQClientStub{
		results: []airQualityResult{
			{err: fmt.Errorf("upstream down")},
			{pm25: 10, pm10: 20},
		},
	}
	client := NewCachedOpenAQClient(next, cache)

	_, _, err := client.GetAirQuality(t.Context(), 62, 10)
	require.Error(t, err)

	pm25, pm10, err := client.GetAirQuality(t.Context(), 62, 10)
	require.NoError(t, err)

	assert.Equal(t, 2, next.calls)
	assert.InDelta(t, 10.0, pm25, 0.001)
	assert.InDelta(t, 20.0, pm10, 0.001)
}

func TestCachedCurrencyClient_GetRates_NormalizesTargetSetForCacheKeys(t *testing.T) {
	cache := newCacheRepoStub()
	next := &cachedCurrencyClientStub{
		response: model.Currency{
			Base:  "NOK",
			Rates: map[string]float64{"EUR": 0.1, "USD": 0.2},
		},
	}
	client := NewCachedCurrencyClient(next, cache)

	first, err := client.GetRates(t.Context(), "nok", "usd", "eur")
	require.NoError(t, err)
	second, err := client.GetRates(t.Context(), "NOK", "EUR", "USD")
	require.NoError(t, err)

	assert.Equal(t, first, second)
	assert.Equal(t, 1, next.calls)
	require.Len(t, next.callTargets, 1)
	assert.Equal(t, []string{"NOK", "EUR", "USD"}, next.callTargets[0])
}

func TestCachedCurrencyClient_GetRates_SeparatesDifferentTargetSets(t *testing.T) {
	cache := newCacheRepoStub()
	next := &cachedCurrencyClientStub{
		response: model.Currency{
			Base:  "NOK",
			Rates: map[string]float64{"EUR": 0.1},
		},
	}
	client := NewCachedCurrencyClient(next, cache)

	_, err := client.GetRates(t.Context(), "NOK", "EUR")
	require.NoError(t, err)

	next.response = model.Currency{
		Base:  "NOK",
		Rates: map[string]float64{"USD": 0.2},
	}

	resp, err := client.GetRates(t.Context(), "NOK", "USD")
	require.NoError(t, err)

	assert.Equal(t, 2, next.calls)
	assert.Equal(t, map[string]float64{"USD": 0.2}, resp.Rates)
}
