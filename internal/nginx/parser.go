package nginx

import (
	"fmt"
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const timestampLayout = "02/Jan/2006:15:04:05 -0700"

const (
	matchIP = iota + 1
	matchTimestamp
	matchRequest
	matchStatus
	matchResponseSize
)

var logLinePattern = regexp.MustCompile(`^(\S+) - \S+ \[([^\]]+)\] "([^"]+)" ([0-9]{3}) (\S+) "[^"]*" "[^"]*"$`)

type request struct {
	method   string
	resource string
	protocol string
}

// Parse преобразует одну строку access-лога NGINX в LogRecord
func Parse(line string) (LogRecord, error) {
	matches := logLinePattern.FindStringSubmatch(line)
	if matches == nil {
		return LogRecord{}, fmt.Errorf("%w: invalid structure", ErrMalformedLine)
	}

	if err := validateIP(matches[matchIP]); err != nil {
		return LogRecord{}, err
	}

	timestamp, err := parseTimestamp(matches[matchTimestamp])
	if err != nil {
		return LogRecord{}, err
	}

	parsedRequest, err := parseRequest(matches[matchRequest])
	if err != nil {
		return LogRecord{}, err
	}

	status, err := parseStatus(matches[matchStatus])
	if err != nil {
		return LogRecord{}, err
	}

	responseSize, err := parseResponseSize(matches[matchResponseSize])
	if err != nil {
		return LogRecord{}, err
	}

	return LogRecord{
		IP:           matches[matchIP],
		Timestamp:    timestamp,
		Method:       parsedRequest.method,
		Resource:     parsedRequest.resource,
		Protocol:     parsedRequest.protocol,
		Status:       status,
		ResponseSize: responseSize,
	}, nil
}

func validateIP(value string) error {
	if net.ParseIP(value) == nil {
		return fmt.Errorf("%w: invalid IP address %q", ErrMalformedLine, value)
	}

	return nil
}

func parseTimestamp(value string) (time.Time, error) {
	timestamp, err := time.Parse(timestampLayout, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: invalid timestamp %q: %w", ErrMalformedLine, value, err)
	}

	return timestamp, nil
}

func parseRequest(value string) (request, error) {
	parts := strings.Fields(value)
	if len(parts) != 3 {
		return request{}, fmt.Errorf("%w: request must contain method, resource and protocol", ErrMalformedLine)
	}

	if _, _, ok := http.ParseHTTPVersion(parts[2]); !ok {
		return request{}, fmt.Errorf("%w: invalid HTTP protocol %q", ErrMalformedLine, parts[2])
	}

	return request{
		method:   parts[0],
		resource: parts[1],
		protocol: parts[2],
	}, nil
}

func parseStatus(value string) (int, error) {
	status, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid HTTP status %q: %w", ErrMalformedLine, value, err)
	}

	if status < 100 || status > 599 {
		return 0, fmt.Errorf("%w: HTTP status %d is outside the range 100 to 599", ErrMalformedLine, status)
	}

	return status, nil
}

func parseResponseSize(value string) (uint64, error) {
	responseSize, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: invalid response size %q: %w", ErrMalformedLine, value, err)
	}

	return responseSize, nil
}
