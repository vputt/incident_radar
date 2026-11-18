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
	}, ignoreMalformedLine)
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
	}, ignoreMalformedLine)
	if err != nil {
		t.Fatalf("ForEachLine() error = %v", err)
	}

	if got != want {
		t.Errorf("ForEachLine() line length = %d, want %d", len(got), len(want))
	}
}

func TestForEachLineMaximumSize(t *testing.T) {
	want := strings.Repeat("x", maxLineSize)
	var got string
	malformedCalled := false

	err := ForEachLine(strings.NewReader(want), func(line string) error {
		got = line

		return nil
	}, func() error {
		malformedCalled = true

		return nil
	})
	if err != nil {
		t.Fatalf("ForEachLine() error = %v", err)
	}

	if got != want {
		t.Errorf("ForEachLine() line length = %d, want %d", len(got), len(want))
	}

	if malformedCalled {
		t.Error("ForEachLine() treated maximum size line as malformed")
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
	}, ignoreMalformedLine)
	if !errors.Is(err, ErrRead) {
		t.Errorf("ForEachLine() error = %v, want %v", err, ErrRead)
	}

	if !errors.Is(err, readErr) {
		t.Errorf("ForEachLine() error = %v, want original error %v", err, readErr)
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
	}, ignoreMalformedLine)
	if !errors.Is(err, handlerErr) {
		t.Errorf("ForEachLine() error = %v, want handler error", err)
	}

	if errors.Is(err, ErrRead) {
		t.Errorf("ForEachLine() error = %v, must not contain %v", err, ErrRead)
	}

	want := []string{"first log line", "second log line"}
	if !slices.Equal(got, want) {
		t.Errorf("ForEachLine() lines = %q, want %q", got, want)
	}
}

func TestForEachLineSkipsOversizedLine(t *testing.T) {
	oversizedLine := strings.Repeat("x", maxLineSize+1)
	reader := strings.NewReader("first log line\n" + oversizedLine + "\nthird log line\n")
	var got []string
	malformedCount := 0

	err := ForEachLine(reader, func(line string) error {
		got = append(got, line)

		return nil
	}, func() error {
		malformedCount++

		return nil
	})
	if err != nil {
		t.Fatalf("ForEachLine() error = %v", err)
	}

	want := []string{"first log line", "third log line"}
	if !slices.Equal(got, want) {
		t.Errorf("ForEachLine() lines = %q, want %q", got, want)
	}

	if malformedCount != 1 {
		t.Errorf("ForEachLine() malformed count = %d, want 1", malformedCount)
	}
}

func TestForEachLineMalformedHandlerError(t *testing.T) {
	handlerErr := errors.New("malformed handler failed")
	reader := strings.NewReader(strings.Repeat("x", maxLineSize+1) + "\nnext log line\n")
	lineHandled := false

	err := ForEachLine(reader, func(_ string) error {
		lineHandled = true

		return nil
	}, func() error {
		return handlerErr
	})
	if !errors.Is(err, handlerErr) {
		t.Errorf("ForEachLine() error = %v, want malformed handler error", err)
	}

	if errors.Is(err, ErrRead) {
		t.Errorf("ForEachLine() error = %v, must not contain %v", err, ErrRead)
	}

	if lineHandled {
		t.Error("ForEachLine() continued after malformed handler error")
	}
}

func ignoreMalformedLine() error {
	return nil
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
