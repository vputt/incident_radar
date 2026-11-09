package app

import (
	"bytes"
	"errors"
	"incidentradar/internal/filter"
	"incidentradar/internal/stats"
	"io"
	"testing"
	"time"
)

const validLogLine = `203.0.113.42 - - [02/Mar/2025:12:01:00 +0300] "GET /api/orders/42 HTTP/2.0" 404 500 "-" "curl/8.0"`

func TestLineProcessorHandleValidLine(t *testing.T) {
	aggregator := stats.NewAggregator()
	processor := newLineProcessor(filter.NewDateRange(nil, nil), aggregator, io.Discard)

	if err := processor.Handle(validLogLine); err != nil {
		t.Fatalf("lineProcessor.Handle() error = %v", err)
	}

	result := aggregator.Result()
	if result.TotalRequests != 1 {
		t.Errorf("Result.TotalRequests = %d, want 1", result.TotalRequests)
	}

	if result.ResponseSize.Max != 500 {
		t.Errorf("Result.ResponseSize.Max = %d, want 500", result.ResponseSize.Max)
	}
}

func TestLineProcessorHandleFiltersByDate(t *testing.T) {
	from := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, time.March, 3, 0, 0, 0, 0, time.UTC)
	aggregator := stats.NewAggregator()
	var warnings bytes.Buffer
	processor := newLineProcessor(filter.NewDateRange(&from, &to), aggregator, &warnings)
	lines := []string{
		`192.0.2.1 - - [28/Feb/2025:23:59:59 +0000] "GET /before HTTP/1.1" 200 100 "-" "curl/8.0"`,
		validLogLine,
		`192.0.2.1 - - [04/Mar/2025:00:00:00 +0000] "GET /after HTTP/1.1" 200 100 "-" "curl/8.0"`,
	}

	for _, line := range lines {
		if err := processor.Handle(line); err != nil {
			t.Fatalf("lineProcessor.Handle() error = %v", err)
		}
	}

	if got := aggregator.Result().TotalRequests; got != 1 {
		t.Errorf("Result.TotalRequests = %d, want 1", got)
	}

	if warnings.Len() != 0 {
		t.Errorf("warnings = %q, want empty output", warnings.String())
	}
}

func TestLineProcessorHandleMalformedLine(t *testing.T) {
	aggregator := stats.NewAggregator()
	var warnings bytes.Buffer
	processor := newLineProcessor(filter.NewDateRange(nil, nil), aggregator, &warnings)

	if err := processor.Handle("this line is intentionally malformed"); err != nil {
		t.Fatalf("lineProcessor.Handle() malformed line error = %v", err)
	}

	if err := processor.Handle(validLogLine); err != nil {
		t.Fatalf("lineProcessor.Handle() valid line error = %v", err)
	}

	wantWarning := malformedLineWarning + "\n"
	if warnings.String() != wantWarning {
		t.Errorf("warnings = %q, want %q", warnings.String(), wantWarning)
	}

	if got := aggregator.Result().TotalRequests; got != 1 {
		t.Errorf("Result.TotalRequests = %d, want 1", got)
	}
}

func TestLineProcessorHandleEmptyLine(t *testing.T) {
	aggregator := stats.NewAggregator()
	var warnings bytes.Buffer
	processor := newLineProcessor(filter.NewDateRange(nil, nil), aggregator, &warnings)
	lines := []string{"", "   ", "\t"}

	for _, line := range lines {
		if err := processor.Handle(line); err != nil {
			t.Fatalf("lineProcessor.Handle(%q) error = %v", line, err)
		}
	}

	if warnings.Len() != 0 {
		t.Errorf("warnings = %q, want empty output", warnings.String())
	}

	if got := aggregator.Result().TotalRequests; got != 0 {
		t.Errorf("Result.TotalRequests = %d, want 0", got)
	}
}

func TestLineProcessorHandleWarningError(t *testing.T) {
	writeErr := errors.New("write failed")
	processor := newLineProcessor(
		filter.NewDateRange(nil, nil),
		stats.NewAggregator(),
		errorWriter{err: writeErr},
	)

	err := processor.Handle("this line is intentionally malformed")
	if !errors.Is(err, writeErr) {
		t.Errorf("lineProcessor.Handle() error = %v, want write error", err)
	}
}

type errorWriter struct {
	err error
}

func (w errorWriter) Write(_ []byte) (int, error) {
	return 0, w.err
}
