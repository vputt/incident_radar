package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"incidentradar/internal/config"
	"incidentradar/internal/source"
	"incidentradar/internal/stream"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte(validLogLine+"\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	var warnings bytes.Buffer

	result, err := Run(t.Context(), config.Config{Path: path}, &http.Client{}, &warnings)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	wantFiles := []string{path}
	if !slices.Equal(result.Files, wantFiles) {
		t.Errorf("Run() Files = %q, want %q", result.Files, wantFiles)
	}

	if result.Statistics.TotalRequests != 1 {
		t.Errorf("Run() TotalRequests = %d, want 1", result.Statistics.TotalRequests)
	}

	if result.Statistics.ResponseSize.Max != 500 {
		t.Errorf("Run() ResponseSize.Max = %d, want 500", result.Statistics.ResponseSize.Max)
	}

	if warnings.Len() != 0 {
		t.Errorf("Run() warnings = %q, want empty output", warnings.String())
	}
}

func TestRunFiltersRecordsByConfiguredDates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	content := strings.Join([]string{
		`192.0.2.1 - - [28/Feb/2025:23:59:59 +0000] "GET /before HTTP/1.1" 200 100 "-" "curl/8.0"`,
		`192.0.2.2 - - [02/Mar/2025:12:00:00 +0000] "GET /inside HTTP/1.1" 404 500 "-" "curl/8.0"`,
		`192.0.2.3 - - [04/Mar/2025:00:00:00 +0000] "GET /after HTTP/1.1" 500 900 "-" "curl/8.0"`,
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	from := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, time.March, 3, 0, 0, 0, 0, time.UTC)
	var warnings bytes.Buffer

	result, err := Run(t.Context(), config.Config{
		Path: path,
		From: &from,
		To:   &to,
	}, &http.Client{}, &warnings)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Statistics.TotalRequests != 1 {
		t.Errorf("Run() TotalRequests = %d, want 1", result.Statistics.TotalRequests)
	}

	if result.Statistics.ResponseSize.Max != 500 {
		t.Errorf("Run() ResponseSize.Max = %d, want 500", result.Statistics.ResponseSize.Max)
	}

	if warnings.Len() != 0 {
		t.Errorf("Run() warnings = %q, want empty output", warnings.String())
	}
}

func TestRunSkipsMalformedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.log")
	content := strings.Join([]string{
		validLogLine,
		"this line is intentionally malformed",
		`192.0.2.2 - - [02/Mar/2025:12:02:00 +0300] "GET /after-error HTTP/1.1" 500 100 "-" "curl/8.0"`,
	}, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	var warnings bytes.Buffer

	result, err := Run(t.Context(), config.Config{Path: path}, &http.Client{}, &warnings)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Statistics.TotalRequests != 2 {
		t.Errorf("Run() TotalRequests = %d, want 2", result.Statistics.TotalRequests)
	}

	wantWarning := malformedLineWarning + "\n"
	if warnings.String() != wantWarning {
		t.Errorf("Run() warnings = %q, want %q", warnings.String(), wantWarning)
	}
}

func TestRunSkipsOversizedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mixed.log")
	content := strings.Repeat("x", 1024*1024+1) + "\n" + validLogLine + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	var warnings bytes.Buffer

	result, err := Run(t.Context(), config.Config{Path: path}, &http.Client{}, &warnings)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.Statistics.TotalRequests != 1 {
		t.Errorf("Run() TotalRequests = %d, want 1", result.Statistics.TotalRequests)
	}

	wantWarning := malformedLineWarning + "\n"
	if warnings.String() != wantWarning {
		t.Errorf("Run() warnings = %q, want %q", warnings.String(), wantWarning)
	}
}

func TestProcessSources(t *testing.T) {
	firstReader := newTrackingReadCloser("first log line\nsecond log line\n")
	secondReader := newTrackingReadCloser("third log line\n")
	firstSource := &fakeSource{name: "first.log", reader: firstReader}
	secondSource := &fakeSource{name: "second.log", reader: secondReader}
	sources := []source.Source{firstSource, secondSource}
	var gotLines []string

	err := processSources(t.Context(), sources, func(line string) error {
		gotLines = append(gotLines, line)

		return nil
	}, func() error { return nil })
	if err != nil {
		t.Fatalf("processSources() error = %v", err)
	}

	wantLines := []string{"first log line", "second log line", "third log line"}
	if !slices.Equal(gotLines, wantLines) {
		t.Errorf("processSources() lines = %q, want %q", gotLines, wantLines)
	}

	for _, src := range []*fakeSource{firstSource, secondSource} {
		if !src.opened {
			t.Errorf("source %q was not opened", src.name)
		}

		if src.openContext != t.Context() {
			t.Errorf("source %q received a different context", src.name)
		}
	}

	for index, reader := range []*trackingReadCloser{firstReader, secondReader} {
		if !reader.closed {
			t.Errorf("reader %d was not closed", index)
		}
	}
}

func TestProcessSourcesOpenError(t *testing.T) {
	openErr := errors.New("open failed")
	failingSource := &fakeSource{name: "broken.log", openErr: openErr}
	nextSource := &fakeSource{
		name:   "next.log",
		reader: newTrackingReadCloser("next log line\n"),
	}

	err := processSources(
		t.Context(),
		[]source.Source{failingSource, nextSource},
		func(_ string) error { return nil },
		func() error { return nil },
	)
	if !errors.Is(err, openErr) {
		t.Errorf("processSources() error = %v, want open error", err)
	}

	if nextSource.opened {
		t.Error("processSources() continued after open error")
	}
}

func TestProcessSourcesReadError(t *testing.T) {
	readErr := errors.New("read failed")
	reader := &trackingReadCloser{Reader: iotest.ErrReader(readErr)}
	src := &fakeSource{name: "broken.log", reader: reader}

	err := processSources(
		t.Context(),
		[]source.Source{src},
		func(_ string) error { return nil },
		func() error { return nil },
	)
	if !errors.Is(err, source.ErrInvalidSource) {
		t.Errorf("processSources() error = %v, want %v", err, source.ErrInvalidSource)
	}

	if !errors.Is(err, stream.ErrRead) {
		t.Errorf("processSources() error = %v, want %v", err, stream.ErrRead)
	}

	if !errors.Is(err, readErr) {
		t.Errorf("processSources() error = %v, want original error %v", err, readErr)
	}

	if !reader.closed {
		t.Error("processSources() did not close reader after read error")
	}
}

func TestProcessSourcesHandlerError(t *testing.T) {
	handlerErr := errors.New("handler failed")
	reader := newTrackingReadCloser("log line\n")
	src := &fakeSource{name: "access.log", reader: reader}

	err := processSources(
		t.Context(),
		[]source.Source{src},
		func(_ string) error { return handlerErr },
		func() error { return nil },
	)
	if !errors.Is(err, handlerErr) {
		t.Errorf("processSources() error = %v, want %v", err, handlerErr)
	}

	if errors.Is(err, stream.ErrRead) {
		t.Errorf("processSources() error = %v, must not contain %v", err, stream.ErrRead)
	}

	if errors.Is(err, source.ErrInvalidSource) {
		t.Errorf("processSources() error = %v, must not contain %v", err, source.ErrInvalidSource)
	}

	if !reader.closed {
		t.Error("processSources() did not close reader after handler error")
	}
}

func TestProcessSourcesCloseError(t *testing.T) {
	closeErr := errors.New("close failed")
	reader := newTrackingReadCloser("log line\n")
	reader.closeErr = closeErr
	src := &fakeSource{name: "access.log", reader: reader}

	err := processSources(
		t.Context(),
		[]source.Source{src},
		func(_ string) error { return nil },
		func() error { return nil },
	)
	if !errors.Is(err, closeErr) {
		t.Errorf("processSources() error = %v, want close error", err)
	}
}

type fakeSource struct {
	name        string
	reader      io.ReadCloser
	openErr     error
	opened      bool
	openContext context.Context
}

func (s *fakeSource) Name() string {
	return s.name
}

func (s *fakeSource) Open(ctx context.Context) (io.ReadCloser, error) {
	s.opened = true
	s.openContext = ctx

	if s.openErr != nil {
		return nil, s.openErr
	}

	return s.reader, nil
}

type trackingReadCloser struct {
	io.Reader
	closeErr error
	closed   bool
}

func newTrackingReadCloser(content string) *trackingReadCloser {
	return &trackingReadCloser{
		Reader: strings.NewReader(content),
	}
}

func (r *trackingReadCloser) Close() error {
	r.closed = true

	return r.closeErr
}
