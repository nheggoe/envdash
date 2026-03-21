package client

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const DefaultTimeOut = 2 * time.Second

var (
	ErrEmptyUrl    = errors.New("url is empty")
	ErrServiceDown = errors.New("service down")
)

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

// HTTPClient wraps an http.Client and provides additional functionality for interacting with a base URL.
type HTTPClient struct {
	*http.Client
	baseURL string
}

// ClientOption configures an HTTPClient.
type ClientOption func(*http.Transport) http.RoundTripper

// WithHeaders wraps the transport to inject the given headers on every request.
func WithHeaders(headers map[string]string) ClientOption {
	return func(base *http.Transport) http.RoundTripper {
		return &headerRoundTripper{base: base, headers: headers}
	}
}

func NewHTTPClient(baseURL string, duration time.Duration, opts ...ClientOption) HTTPClient {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 10, //nolint:mnd
	}

	var rt http.RoundTripper = transport
	for _, opt := range opts {
		rt = opt(transport)
	}

	return HTTPClient{
		Client: &http.Client{
			Timeout:   duration,
			Transport: rt,
		},
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

// Get sends a GET request to the specified path relative to the base URL and returns the HTTP response.
func (c *HTTPClient) Get(ctx context.Context, path string) (*http.Response, error) {
	url := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	slog.Debug(
		"build new request",
		"method", req.Method,
		"url", req.URL,
	)
	return c.Do(req)
}

// Probe sends an HTTP GET request to the specified path and returns the status code and error, if any.
func (c *HTTPClient) Probe(ctx context.Context, name, path string) (statusCode int, err error) {
	path = strings.TrimSpace(path)
	url := c.baseURL + path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		err = fmt.Errorf("error build request for %s: %w", name, err)
		return
	}
	slog.Debug(
		"built new request",
		"name", name,
		"method", req.Method,
		"url", req.URL,
	)

	res, err := c.Do(req)
	if err != nil {
		err = fmt.Errorf("request %s failed: %w", name, err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		err = fmt.Errorf("%q is down: %w", name, ErrServiceDown)
	}
	statusCode = res.StatusCode
	return
}
