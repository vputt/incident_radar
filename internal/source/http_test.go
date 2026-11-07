package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewHTTPSource(t *testing.T) {
	client := &http.Client{}

	tests := []struct {
		name   string
		rawURL string
	}{
		{
			name:   "http URL",
			rawURL: "http://example.com/access.log",
		},
		{
			name:   "https URL with query",
			rawURL: "https://example.com/access.txt?download=true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			remote, err := newHTTPSource(tt.rawURL, client)
			if err != nil {
				t.Fatalf("newHTTPSource() error = %v", err)
			}

			if remote.Name() != tt.rawURL {
				t.Errorf("Name() = %q, want %q", remote.Name(), tt.rawURL)
			}
		})
	}
}

func TestNewHTTPSourceErrors(t *testing.T) {
	client := &http.Client{}

	tests := []struct {
		name   string
		rawURL string
		client *http.Client
	}{
		{
			name:   "nil client",
			rawURL: "http://example.com/access.log",
		},
		{
			name:   "unsupported scheme",
			rawURL: "ftp://example.com/access.log",
			client: client,
		},
		{
			name:   "missing host",
			rawURL: "http:///access.log",
			client: client,
		},
		{
			name:   "unsupported extension",
			rawURL: "http://example.com/access.csv",
			client: client,
		},
		{
			name:   "invalid URL",
			rawURL: "http://example.com/%",
			client: client,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newHTTPSource(tt.rawURL, tt.client)
			if !errors.Is(err, ErrInvalidSource) {
				t.Errorf("newHTTPSource() error = %v, want ErrInvalidSource", err)
			}
		})
	}
}

func TestHTTPSourceOpen(t *testing.T) {
	const content = "first log line\nsecond log line\n"

	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(response, content)
	}))
	t.Cleanup(server.Close)

	remote, err := newHTTPSource(server.URL+"/access.txt", server.Client())
	if err != nil {
		t.Fatalf("newHTTPSource() error = %v", err)
	}

	reader, err := remote.Open(context.Background())
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}

	t.Cleanup(func() {
		if closeErr := reader.Close(); closeErr != nil {
			t.Errorf("Close() error = %v", closeErr)
		}
	})

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}

	if string(got) != content {
		t.Errorf("content = %q, want %q", string(got), content)
	}
}

func TestHTTPSourceOpenClosesBodyForErrorStatus(t *testing.T) {
	body := &trackingBody{
		Reader: strings.NewReader("not found"),
	}
	client := &http.Client{
		Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Status:     "404 Not Found",
				Header:     make(http.Header),
				Body:       body,
			}, nil
		}),
	}

	remote, err := newHTTPSource("http://example.com/access.txt", client)
	if err != nil {
		t.Fatalf("newHTTPSource() error = %v", err)
	}

	reader, err := remote.Open(context.Background())
	if reader != nil {
		t.Error("Open() returned a reader, want nil")
	}

	if !errors.Is(err, ErrInvalidSource) {
		t.Errorf("Open() error = %v, want ErrInvalidSource", err)
	}

	if !body.closed {
		t.Error("Open() did not close response body")
	}
}

func TestHTTPSourceOpenTransportError(t *testing.T) {
	transportErr := errors.New("transport unavailable")
	client := &http.Client{
		Transport: roundTripperFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, transportErr
		}),
	}

	remote, err := newHTTPSource("http://example.com/access.txt", client)
	if err != nil {
		t.Fatalf("newHTTPSource() error = %v", err)
	}

	_, err = remote.Open(context.Background())
	if !errors.Is(err, ErrInvalidSource) {
		t.Errorf("Open() error = %v, want ErrInvalidSource", err)
	}

	if !errors.Is(err, transportErr) {
		t.Errorf("Open() error = %v, want transport error", err)
	}
}

func TestHTTPSourceOpenCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	remote, err := newHTTPSource("http://example.com/access.txt", &http.Client{})
	if err != nil {
		t.Fatalf("newHTTPSource() error = %v", err)
	}

	_, err = remote.Open(ctx)
	if !errors.Is(err, ErrInvalidSource) {
		t.Errorf("Open() error = %v, want ErrInvalidSource", err)
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Open() error = %v, want context.Canceled", err)
	}
}

type roundTripperFunc func(request *http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type trackingBody struct {
	io.Reader
	closed bool
}

func (b *trackingBody) Close() error {
	b.closed = true
	return nil
}
