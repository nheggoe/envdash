package client

import (
	"envdash/internal/config"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCurrencyClientImpl_GetRates(t *testing.T) {
	server := fixtureProxy(t, "currency", config.CurrencyAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewCurrencyClient(server.URL)
	currency, err := client.GetRates(t.Context(), "NOK")
	require.NoError(t, err)

	assert.Equal(t, 1.0, currency.Rates["NOK"])
	assert.Equal(t, 0.089589, currency.Rates["EUR"])
	assert.Equal(t, 0.104552, currency.Rates["USD"])
	assert.Greater(t, len(currency.Rates), 100)
}

func TestCurrencyClientImpl_GetRates_EmptyBase(t *testing.T) {
	client := NewCurrencyClient("http://unused")
	_, err := client.GetRates(t.Context(), "")
	require.Error(t, err)

	_, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.ErrorIs(t, err, ErrCurrencyEmptyBase)
}

func TestCurrencyClientImpl_GetRates_BadStatus(t *testing.T) {
	server := statusServer(http.StatusNotFound)
	defer server.Close()

	client := NewCurrencyClient(server.URL)
	_, err := client.GetRates(t.Context(), "INVALID")
	require.Error(t, err)

	apiErr, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
}

func TestCurrencyClientImpl_GetRates_EmptyRates(t *testing.T) {
	server := fixtureServer([]byte(`{"base":"NOK","rates":null}`))
	defer server.Close()

	client := NewCurrencyClient(server.URL)
	_, err := client.GetRates(t.Context(), "NOK")
	require.Error(t, err)

	_, ok := errors.AsType[*APIError](err)
	require.True(t, ok)
	assert.ErrorIs(t, err, ErrCurrencyEmptyRates)
}

func TestCurrencyClientImpl_Validate(t *testing.T) {
	server := fixtureProxy(t, "currency", config.CurrencyAPIURL.LookupOrDefault())
	defer server.Close()

	client := NewCurrencyClient(server.URL)
	require.NoError(t, client.Validate(t.Context(), "NOK"))
}

func TestCurrencyClientImpl_Status(t *testing.T) {
	server := statusServer(http.StatusOK)
	defer server.Close()

	client := NewCurrencyClient(server.URL)
	assert.Equal(t, http.StatusOK, client.Status(t.Context()))
}
