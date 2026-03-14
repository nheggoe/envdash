package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Base struct {
	HTTP    *http.Client
	BaseURL string
}

func NewBase(baseURL string, client *http.Client) Base {
	return Base{HTTP: client, BaseURL: strings.TrimRight(baseURL, "/")}
}

type RestClient interface {
	Status() (int, error)
	Do(r http.Request) (http.Response, error)
}

var (
	ErrEmptyUrl    = errors.New("url is empty")
	ErrServiceDown = errors.New("service down")
)

func Probe(ctx context.Context, client *http.Client, name, url string) (statusCode int, err error) {
	url = strings.TrimSpace(url)
	if url == "" {
		err = fmt.Errorf("err while probing %s: %w", name, ErrEmptyUrl)
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		err = fmt.Errorf("build request for %s: %w", name, err)
		return
	}

	res, err := client.Do(req)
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
