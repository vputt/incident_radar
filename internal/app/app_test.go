package app

import (
	"context"
	"errors"
	"incidentradar/internal/config"
	"incidentradar/internal/source"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte("first log line\nsecond log line\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	result, err := Run(t.Context(), config.Config{Path: path}, &http.Client{})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	wantFiles := []string{path}
	if !slices.Equal(result.Files, wantFiles) {
		t.Errorf("Run() Files = %q, want %q", result.Files, wantFiles)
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
	})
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
	)
	if !errors.Is(err, readErr) {
		t.Errorf("processSources() error = %v, want read error", err)
	}

	if !reader.closed {
		t.Error("processSources() did not close reader after read error")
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
