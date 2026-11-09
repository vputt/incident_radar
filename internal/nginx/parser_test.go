package nginx

import (
	"errors"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		line string
		want LogRecord
	}{
		{
			name: "request without authenticated user",
			line: `93.180.71.3 - - [17/May/2015:08:05:32 +0000] "GET /downloads/product_1 HTTP/1.1" 304 0 "-" "Debian APT-HTTP/1.3"`,
			want: LogRecord{
				IP:           "93.180.71.3",
				Timestamp:    mustParseTimestamp(t, "17/May/2015:08:05:32 +0000"),
				Method:       "GET",
				Resource:     "/downloads/product_1",
				Protocol:     "HTTP/1.1",
				Status:       304,
				ResponseSize: 0,
			},
		},
		{
			name: "authenticated user and timezone offset",
			line: `203.0.113.42 - alice [02/Mar/2025:12:01:00 +0300] "POST /api/orders/42 HTTP/2.0" 201 500 "https://example.com/" "curl/8.0"`,
			want: LogRecord{
				IP:           "203.0.113.42",
				Timestamp:    mustParseTimestamp(t, "02/Mar/2025:12:01:00 +0300"),
				Method:       "POST",
				Resource:     "/api/orders/42",
				Protocol:     "HTTP/2.0",
				Status:       201,
				ResponseSize: 500,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.line)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if got != tt.want {
				t.Errorf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseMalformedLine(t *testing.T) {
	tests := []struct {
		name string
		line string
	}{
		{
			name: "empty line",
			line: "",
		},
		{
			name: "unstructured line",
			line: "this line is intentionally malformed",
		},
		{
			name: "invalid IP address",
			line: `not-an-ip - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 10 "-" "curl/8.0"`,
		},
		{
			name: "invalid timestamp",
			line: `192.0.2.1 - - [40/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 10 "-" "curl/8.0"`,
		},
		{
			name: "request without protocol",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET /" 200 10 "-" "curl/8.0"`,
		},
		{
			name: "invalid protocol",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / FTP/1.0" 200 10 "-" "curl/8.0"`,
		},
		{
			name: "non-numeric status",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" abc 10 "-" "curl/8.0"`,
		},
		{
			name: "status with sign",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" +200 10 "-" "curl/8.0"`,
		},
		{
			name: "four-digit status",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 0200 10 "-" "curl/8.0"`,
		},
		{
			name: "status outside valid range",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 999 10 "-" "curl/8.0"`,
		},
		{
			name: "non-numeric response size",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 unknown "-" "curl/8.0"`,
		},
		{
			name: "negative response size",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 -1 "-" "curl/8.0"`,
		},
		{
			name: "missing user agent",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 10 "-"`,
		},
		{
			name: "unexpected trailing data",
			line: `192.0.2.1 - - [17/May/2015:08:05:32 +0000] "GET / HTTP/1.1" 200 10 "-" "curl/8.0" trailing`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.line)
			if !errors.Is(err, ErrMalformedLine) {
				t.Errorf("Parse() error = %v, want ErrMalformedLine", err)
			}
		})
	}
}

func mustParseTimestamp(t *testing.T, value string) time.Time {
	t.Helper()

	timestamp, err := time.Parse(timestampLayout, value)
	if err != nil {
		t.Fatalf("time.Parse() error = %v", err)
	}

	return timestamp
}
