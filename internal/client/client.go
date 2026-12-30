package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

const DefaultTimeout = 2 * time.Second

// APIError is the unified error type for all API client operations.
type APIError struct {
	Service    string
	StatusCode int
	Err        error
}

func (e *APIError) Error() string {
	if e.StatusCode != 0 && e.Err != nil {
		return fmt.Sprintf("%s: status %d: %s", e.Service, e.StatusCode, e.Err)
	}
	if e.StatusCode != 0 {
		return fmt.Sprintf("%s: status %d", e.Service, e.StatusCode)
	}
	if e.Err != nil {
		return fmt.Sprintf("%s: %s", e.Service, e.Err)
	}
	return fmt.Sprintf("%s: unknown error", e.Service)
}

func (e *APIError) Unwrap() error {
	return e.Err
}

const maxErrorBodySize = 512

var errHTTPResponseBody = errors.New("response body")

func readResponseBody(res *http.Response) string {
	body, _ := io.ReadAll(io.LimitReader(res.Body, maxErrorBodySize))
	_, _ = io.Copy(io.Discard, res.Body)
	return strings.TrimSpace(string(body))
}

func newHTTPStatusError(service string, res *http.Response) *APIError {
	body := readResponseBody(res)
	if body != "" {
		return &APIError{Service: service, StatusCode: res.StatusCode, Err: fmt.Errorf("%w: %s", errHTTPResponseBody, body)}
	}
	return &APIError{Service: service, StatusCode: res.StatusCode}
}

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
	slog.Debug("build new request",
		slog.String("method", req.Method),
		slog.String("url", req.URL.Redacted()),
	)
	return c.Do(req)
}
