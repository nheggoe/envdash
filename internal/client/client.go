package client

import (
	"context"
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

