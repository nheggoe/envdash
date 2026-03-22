package client

import (
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

// ClientOption wraps an http.RoundTripper to add behaviour (headers, rate limiting, etc.).
type ClientOption func(http.RoundTripper) http.RoundTripper

// WithHeaders wraps the transport to inject the given headers on every request.
func WithHeaders(headers map[string]string) ClientOption {
	return func(base http.RoundTripper) http.RoundTripper {
		return &headerRoundTripper{base: base, headers: headers}
	}
}

// WithRateLimit wraps the transport to enforce a minimum interval between requests.
func WithRateLimit(interval time.Duration) ClientOption {
	limiter := rate.NewLimiter(rate.Every(interval), 1)
	return func(base http.RoundTripper) http.RoundTripper {
		return &rateLimitedRoundTripper{base: base, limiter: limiter}
	}
}

// headerRoundTripper wraps an http.RoundTripper and injects headers into every request.
type headerRoundTripper struct {
	base    http.RoundTripper
	headers map[string]string
}

func (rt *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	for k, v := range rt.headers {
		req.Header.Set(k, v)
	}
	return rt.base.RoundTrip(req)
}

// rateLimitedRoundTripper wraps an http.RoundTripper and enforces a minimum interval between requests.
type rateLimitedRoundTripper struct {
	base    http.RoundTripper
	limiter *rate.Limiter
}

func (rt *rateLimitedRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := rt.limiter.Wait(req.Context()); err != nil {
		return nil, err
	}
	return rt.base.RoundTrip(req)
}
