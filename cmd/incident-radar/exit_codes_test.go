package main

import (
	"bytes"
	"errors"
	"incidentradar/internal/config"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReadErrorExitCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000000")
		_, _ = io.WriteString(w, "incomplete body")
	}))
	t.Cleanup(server.Close)

	inputURL := server.URL + "/access.log"
	outputPath := filepath.Join(t.TempDir(), "report.json")
	args := []string{
		"--path", inputURL,
		"--format", "json",
		"--output", outputPath,
	}
	var stderr bytes.Buffer
	code := run(t.Context(), args, io.Discard, &stderr, server.Client())

	if code != exitUsageError {
		t.Errorf("run() code = %d, want %d", code, exitUsageError)
	}

	if !strings.Contains(stderr.String(), "read stream") {
		t.Errorf("run() stderr = %q, want read stream error", stderr.String())
	}

	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("os.Stat() error = %v, want %v", err, os.ErrNotExist)
	}
}

func TestRunWarningWriteErrorExitCode(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "malformed.log")
	outputPath := filepath.Join(directory, "report.json")
	writeIntegrationLog(t, inputPath, "malformed line\n")

	args := []string{
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	}
	writeErr := errors.New("write failed")

	code := run(t.Context(), args, io.Discard, failingWriter{err: writeErr}, &http.Client{})
	if code != exitInternalError {
		t.Errorf("run() code = %d, want %d", code, exitInternalError)
	}

	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("os.Stat() error = %v, want %v", err, os.ErrNotExist)
	}
}

func TestRunInvalidOutputDirectoryExitCode(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	outputPath := filepath.Join(directory, "missing", "report.json")
	writeIntegrationLog(t, inputPath, validRunLogLine+"\n")

	args := []string{
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitUsageError {
		t.Errorf("run() code = %d, want %d", code, exitUsageError)
	}

	if !strings.Contains(stderr.String(), "invalid output") {
		t.Errorf("run() stderr = %q, want invalid output error", stderr.String())
	}

	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("os.Stat() error = %v, want %v", err, os.ErrNotExist)
	}
}

func TestRunStdoutWriteErrorExitCode(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "access.log")
	writeIntegrationLog(t, inputPath, validRunLogLine+"\n")
	writeErr := errors.New("stdout failed")
	var stderr bytes.Buffer

	code := run(t.Context(), []string{"--path", inputPath}, failingWriter{err: writeErr}, &stderr, &http.Client{})
	if code != exitInternalError {
		t.Errorf("run() code = %d, want %d", code, exitInternalError)
	}
	if !strings.Contains(stderr.String(), "write report to stdout") || !strings.Contains(stderr.String(), writeErr.Error()) {
		t.Errorf("run() stderr = %q, want stdout write error", stderr.String())
	}
}

func TestReportErrorInternalErrorExitCode(t *testing.T) {
	internalErr := errors.New("internal failure")
	var stderr bytes.Buffer

	code := reportError(&stderr, internalErr)
	if code != exitInternalError {
		t.Errorf("reportError() code = %d, want %d", code, exitInternalError)
	}

	const wantStderr = "ERROR: internal failure\n"
	if stderr.String() != wantStderr {
		t.Errorf("reportError() stderr = %q, want %q", stderr.String(), wantStderr)
	}
}

func TestReportErrorWriterFailureExitCode(t *testing.T) {
	writeErr := errors.New("stderr failed")

	code := reportError(failingWriter{err: writeErr}, config.ErrInvalidConfig)
	if code != exitInternalError {
		t.Errorf("reportError() code = %d, want %d", code, exitInternalError)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write(_ []byte) (int, error) {
	return 0, w.err
}
