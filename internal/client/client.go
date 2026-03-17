package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const DefaultTimeOut = 2 * time.Second

var (
	ErrEmptyUrl    = errors.New("url is empty")
	ErrServiceDown = errors.New("service down")
)

// HTTPClient wraps an http.Client and provides additional functionality for interacting with a base URL.
type HTTPClient struct {
	*http.Client
	baseURL string
}

func NewHTTPClient(baseURL string, duration time.Duration) HTTPClient {
	return HTTPClient{
		Client: &http.Client{
			Timeout: duration,
			Transport: &http.Transport{
				MaxIdleConnsPerHost: 10, //nolint:mnd
			},
		},
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (c *HTTPClient) Get(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

func (c *HTTPClient) Probe(ctx context.Context, name, url string) (statusCode int, err error) {
	url = strings.TrimSpace(url)
	if url == "" {
		err = fmt.Errorf("err while probing %s: %w", name, ErrEmptyUrl)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		err = fmt.Errorf("error build request for %s: %w", name, err)
		return
	}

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
