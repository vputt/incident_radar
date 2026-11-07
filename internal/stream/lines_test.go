package stream

import (
	"bufio"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestForEachLine(t *testing.T) {
	reader := strings.NewReader("first log line\nsecond log line\nthird log line")
	want := []string{
		"first log line",
		"second log line",
		"third log line",
	}
	got := make([]string, 0, len(want))

	err := ForEachLine(reader, func(line string) error {
		got = append(got, line)

		return nil
	})
	if err != nil {
		t.Fatalf("ForEachLine() error = %v", err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("ForEachLine() lines = %q, want %q", got, want)
	}
}

func TestForEachLineLongLine(t *testing.T) {
	want := strings.Repeat("x", bufio.MaxScanTokenSize+1)
	var got string

	err := ForEachLine(strings.NewReader(want), func(line string) error {
		got = line

		return nil
	})
	if err != nil {
		t.Fatalf("ForEachLine() error = %v", err)
	}

	if got != want {
		t.Errorf("ForEachLine() line length = %d, want %d", len(got), len(want))
	}
}

func TestForEachLineReaderError(t *testing.T) {
	readErr := errors.New("read failed")
	reader := &readerWithError{
		reader: strings.NewReader("first log line\n"),
		err:    readErr,
	}
	var got []string

	err := ForEachLine(reader, func(line string) error {
		got = append(got, line)

		return nil
	})
	if !errors.Is(err, readErr) {
		t.Errorf("ForEachLine() error = %v, want read error", err)
	}

	want := []string{"first log line"}
	if !slices.Equal(got, want) {
		t.Errorf("ForEachLine() lines = %q, want %q", got, want)
	}
}

func TestForEachLineHandlerError(t *testing.T) {
	handlerErr := errors.New("handler failed")
	reader := strings.NewReader("first log line\nsecond log line\nthird log line")
	var got []string

	err := ForEachLine(reader, func(line string) error {
		got = append(got, line)
		if line == "second log line" {
			return handlerErr
		}

		return nil
	})
	if !errors.Is(err, handlerErr) {
		t.Errorf("ForEachLine() error = %v, want handler error", err)
	}

	want := []string{"first log line", "second log line"}
	if !slices.Equal(got, want) {
		t.Errorf("ForEachLine() lines = %q, want %q", got, want)
	}
}

type readerWithError struct {
	reader io.Reader
	err    error
}

func (r *readerWithError) Read(buffer []byte) (int, error) {
	read, err := r.reader.Read(buffer)
	if errors.Is(err, io.EOF) {
		return 0, r.err
	}

	return read, err
}
