package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSuccess(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	if err := os.WriteFile(inputPath, []byte("first log line\nsecond log line\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	args := []string{
		"--path", inputPath,
		"--format", "json",
		"--output", filepath.Join(directory, "report.json"),
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Errorf("run() code = %d, want %d", code, exitSuccess)
	}

	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty output", stderr.String())
	}
}

func TestRunInvalidConfig(t *testing.T) {
	var stderr bytes.Buffer

	code := run(t.Context(), nil, io.Discard, &stderr, &http.Client{})
	if code != exitUsageError {
		t.Errorf("run() code = %d, want %d", code, exitUsageError)
	}

	if !strings.Contains(stderr.String(), "ERROR:") {
		t.Errorf("run() stderr = %q, want error message", stderr.String())
	}

	if !strings.Contains(stderr.String(), "--path is required") {
		t.Errorf("run() stderr = %q, want missing path message", stderr.String())
	}
}

func TestRunInvalidSource(t *testing.T) {
	directory := t.TempDir()
	args := []string{
		"--path", filepath.Join(directory, "missing.log"),
		"--format", "json",
		"--output", filepath.Join(directory, "report.json"),
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitUsageError {
		t.Errorf("run() code = %d, want %d", code, exitUsageError)
	}

	if !strings.Contains(stderr.String(), "ERROR:") {
		t.Errorf("run() stderr = %q, want error message", stderr.String())
	}

	if !strings.Contains(stderr.String(), "matched no files") {
		t.Errorf("run() stderr = %q, want missing source message", stderr.String())
	}
}
