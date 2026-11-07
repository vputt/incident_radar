package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
)

type httpSource struct {
	url    string
	client *http.Client
}

func newHTTPSource(rawURL string, client *http.Client) (httpSource, error) {
	if client == nil {
		return httpSource{}, fmt.Errorf("%w: HTTP client is nil", ErrInvalidSource)
	}

	if err := validateHTTPURL(rawURL); err != nil {
		return httpSource{}, err
	}

	return httpSource{
		url:    rawURL,
		client: client,
	}, nil
}

func (s httpSource) Name() string {
	return s.url
}

func (s httpSource) Open(ctx context.Context) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: create request for %q: %w", ErrInvalidSource, s.url, err)
	}

	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: request source %q: %w", ErrInvalidSource, s.url, err)
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		statusErr := fmt.Errorf("%w: source %q returned HTTP status %s", ErrInvalidSource, s.url, response.Status)

		return nil, errors.Join(statusErr, response.Body.Close())
	}

	return response.Body, nil
}

func validateHTTPURL(rawURL string) error {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("%w: invalid URL %q: %w", ErrInvalidSource, rawURL, err)
	}

	switch parsedURL.Scheme {
	case "http", "https":
	default:
		return fmt.Errorf("%w: unsupported URL scheme %q", ErrInvalidSource, parsedURL.Scheme)
	}

	if parsedURL.Hostname() == "" {
		return fmt.Errorf("%w: URL %q has no host", ErrInvalidSource, rawURL)
	}

	switch path.Ext(parsedURL.Path) {
	case ".log", ".txt":
		return nil
	default:
		return fmt.Errorf("%w: URL path must have .log or .txt extension", ErrInvalidSource)
	}
}
