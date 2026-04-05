package client

import (
	"context"
	"encoding/json"
	"envdash/internal/model"
	"envdash/internal/repo"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

// Cache TTLs per data source. Volatile data (weather, AQ) expires quickly;
// stable data (countries) is kept longer to minimise upstream requests.
const (
	countryCacheTTL    = 24 * time.Hour
	forecastCacheTTL   = 15 * time.Minute
	airQualityCacheTTL = 10 * time.Minute
	currencyCacheTTL   = 1 * time.Hour
)

var errUnexpectedCacheType = errors.New("unexpected cached value type")

// Cached*Client types are decorators that wrap the corresponding raw client,
// adding Firestore-backed caching with singleflight deduplication.
// Each implements the same interface as the raw client it wraps.

// ==================== Country ====================

type CachedCountryClient struct {
	next  CountryClient
	cache repo.CacheRepo
	group singleflight.Group
}

func NewCachedCountryClient(next CountryClient, cache repo.CacheRepo) *CachedCountryClient {
	return &CachedCountryClient{next: next, cache: cache}
}

func (c *CachedCountryClient) GetByCode(ctx context.Context, code string) (model.Country, error) {
	key := "country:code:" + strings.ToUpper(strings.TrimSpace(code))

	return doCachedJSON(ctx, c.cache, &c.group, key, countryCacheTTL, func(ctx context.Context) (model.Country, error) {
		countries, err := c.next.GetByCodes(ctx, code)
		if err != nil {
			return model.Country{}, err
		}
		if len(countries) == 0 {
			return model.Country{}, NewErrCountryLookup(fmt.Sprintf("invalid ISO 3166-1 alpha-2 code: %q", code))
		}
		return countries[0], nil
	})
}

func (c *CachedCountryClient) GetByCodes(ctx context.Context, codes ...string) ([]model.Country, error) {
	if len(codes) == 1 {
		country, err := c.GetByCode(ctx, codes[0])
		if err != nil {
			return nil, err
		}
		return []model.Country{country}, nil
	}

	normalized := normalizeKeys(codes...)
	key := "country:codes:" + strings.Join(normalized, ",")

	return doCachedJSON(ctx, c.cache, &c.group, key, countryCacheTTL, func(ctx context.Context) ([]model.Country, error) {
		return c.next.GetByCodes(ctx, normalized...)
	})
}

func (c *CachedCountryClient) GetByName(ctx context.Context, name string) (model.Country, error) {
	key := "country:name:" + url.QueryEscape(strings.ToLower(strings.TrimSpace(name)))

	return doCachedJSON(ctx, c.cache, &c.group, key, countryCacheTTL, func(ctx context.Context) (model.Country, error) {
		return c.next.GetByName(ctx, name)
	})
}

// ==================== Meteo ====================

type CachedMeteoClient struct {
	next  MeteoClient
	cache repo.CacheRepo
	group singleflight.Group
}

type cachedForecast struct {
	Temps []float64 `json:"temps"`
	Precs []float64 `json:"precs"`
}

func NewCachedMeteoClient(next MeteoClient, cache repo.CacheRepo) *CachedMeteoClient {
	return &CachedMeteoClient{next: next, cache: cache}
}

func (c *CachedMeteoClient) GetForecast(ctx context.Context, lat, lon float64) ([]float64, []float64, error) {
	key := fmt.Sprintf("meteo:%s:%s", formatCoordinate(lat), formatCoordinate(lon))

	forecast, err := doCachedJSON(ctx, c.cache, &c.group, key, forecastCacheTTL, func(ctx context.Context) (cachedForecast, error) {
		temps, precs, err := c.next.GetForecast(ctx, lat, lon)
		if err != nil {
			return cachedForecast{}, err
		}
		return cachedForecast{Temps: temps, Precs: precs}, nil
	})
	if err != nil {
		return nil, nil, err
	}

	return forecast.Temps, forecast.Precs, nil
}

// ==================== OpenAQ ====================

type CachedOpenAQClient struct {
	next  OpenAQClient
	cache repo.CacheRepo
	group singleflight.Group
}

type cachedAirQuality struct {
	PM25 float64 `json:"pm25"`
	PM10 float64 `json:"pm10"`
}

func NewCachedOpenAQClient(next OpenAQClient, cache repo.CacheRepo) *CachedOpenAQClient {
	return &CachedOpenAQClient{next: next, cache: cache}
}

func (c *CachedOpenAQClient) GetAirQuality(ctx context.Context, lat, lon float64) (float64, float64, error) {
	key := fmt.Sprintf("aq:%s:%s", formatCoordinate(lat), formatCoordinate(lon))

	aq, err := doCachedJSON(ctx, c.cache, &c.group, key, airQualityCacheTTL, func(ctx context.Context) (cachedAirQuality, error) {
		pm25, pm10, err := c.next.GetAirQuality(ctx, lat, lon)
		if err != nil {
			return cachedAirQuality{}, err
		}
		return cachedAirQuality{PM25: pm25, PM10: pm10}, nil
	})
	if err != nil {
		return -1, -1, err
	}

	return aq.PM25, aq.PM10, nil
}

// ==================== Currency ====================

type CachedCurrencyClient struct {
	next  CurrencyClient
	cache repo.CacheRepo
	group singleflight.Group
}

func (c *CachedCurrencyClient) Validate(ctx context.Context, currencyCodes ...string) error {
	for _, code := range currencyCodes {
		if _, err := c.GetRates(ctx, code, code); err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidCurrency, code)
		}
	}
	return nil
}

func NewCachedCurrencyClient(next CurrencyClient, cache repo.CacheRepo) *CachedCurrencyClient {
	return &CachedCurrencyClient{next: next, cache: cache}
}

func (c *CachedCurrencyClient) GetRates(ctx context.Context, base string, targets ...string) (model.Currency, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	targets = normalizeKeys(targets...)
	key := "currency:base:" + base + ":targets:" + strings.Join(targets, ",")

	rates, err := doCachedJSON(ctx, c.cache, &c.group, key, currencyCacheTTL, func(ctx context.Context) (model.Currency, error) {
		return c.next.GetRates(ctx, base, targets...)
	})
	if err != nil {
		return model.Currency{}, err
	}

	return rates, nil
}

// ==================== Shared helpers ====================

// doCachedJSON is the shared cache-aside logic for all cached clients.
// Flow: check cache -> on miss, enter singleflight -> double-check cache ->
// fetch from upstream -> store result. Singleflight ensures concurrent
// requests for the same key only trigger one upstream call.
func doCachedJSON[T any](
	ctx context.Context,
	cache repo.CacheRepo,
	group *singleflight.Group,
	key string,
	ttl time.Duration,
	fetch func(context.Context) (T, error),
) (T, error) {
	if cached, ok := getCachedJSON[T](ctx, cache, key); ok {
		return cached, nil
	}

	value, err, _ := group.Do(key, func() (any, error) {
		if cached, ok := getCachedJSON[T](ctx, cache, key); ok {
			return cached, nil
		}

		result, err := fetch(ctx)
		if err != nil {
			return zeroValue[T](), err
		}

		setCachedJSON(ctx, cache, key, result, ttl)
		return result, nil
	})
	if err != nil {
		return zeroValue[T](), err
	}

	typed, ok := value.(T)
	if !ok {
		return zeroValue[T](), fmt.Errorf("%w: got %T", errUnexpectedCacheType, value)
	}
	return typed, nil
}

func getCachedJSON[T any](ctx context.Context, cache repo.CacheRepo, key string) (T, bool) {
	raw, ok, err := cache.GetCache(ctx, key)
	if err != nil || !ok {
		return zeroValue[T](), false
	}

	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return zeroValue[T](), false
	}
	return value, true
}

func setCachedJSON(ctx context.Context, cache repo.CacheRepo, key string, value any, ttl time.Duration) {
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}
	if err := cache.SetCache(ctx, key, raw, ttl); err != nil {
		slog.Warn("cache set failed", "key", key, "error", err)
	}
}

func formatCoordinate(value float64) string {
	return fmt.Sprintf("%.4f", value)
}

// normalizeKeys uppercases, deduplicates, and sorts string keys
// so that different orderings of the same set produce the same cache key.
func normalizeKeys(targets ...string) []string {
	seen := make(map[string]struct{}, len(targets))
	normalized := make([]string, 0, len(targets))

	for _, target := range targets {
		target = strings.ToUpper(strings.TrimSpace(target))
		if target == "" {
			continue
		}
		if _, ok := seen[target]; ok {
			continue
		}
		seen[target] = struct{}{}
		normalized = append(normalized, target)
	}

	slices.Sort(normalized)
	return normalized
}

// zeroValue returns the zero value of a type, to avoid the dance:
//
//	var zero T
//	return zero
func zeroValue[T any]() (_ T) {
	return
}
