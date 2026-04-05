package client

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const DefaultTimeOut = 2 * time.Second

// HTTPClient wraps an http.Client and provides additional functionality for interacting with a base URL.
type HTTPClient struct {
	*http.Client
	baseURL string
}

func NewHTTPClient(baseURL string, duration time.Duration, opts ...Option) HTTPClient {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 10, //nolint:mnd
	}

	var rt http.RoundTripper = transport
	for _, opt := range opts {
		rt = opt(rt)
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

// Probe sends an HTTP GET request to the specified path and returns the upstream
// status code. It only returns an error when the probe itself fails.
func (c *HTTPClient) Probe(ctx context.Context, path string) (int, error) {
	url := c.baseURL + strings.TrimSpace(path)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("probe request build failed: %w", err)
	}

	res, err := c.Do(req)
	if err != nil {
		return 0, fmt.Errorf("probe request failed: %w", err)
	}
	defer res.Body.Close()

	return res.StatusCode, nil
}
