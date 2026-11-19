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

const validRunLogLine = `203.0.113.42 - - [02/Mar/2025:12:01:00 +0300] "GET /api/orders/42 HTTP/2.0" 404 500 "-" "curl/8.0"`

func TestRunSuccess(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	if err := os.WriteFile(inputPath, []byte(validRunLogLine+"\n"), 0o600); err != nil {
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

func TestRunMalformedLineWarning(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "mixed.log")
	content := "this line is intentionally malformed\n" + validRunLogLine + "\n"
	if err := os.WriteFile(inputPath, []byte(content), 0o600); err != nil {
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

	wantWarning := "WARN: skipped malformed log line\n"
	if stderr.String() != wantWarning {
		t.Errorf("run() stderr = %q, want %q", stderr.String(), wantWarning)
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

func TestRunExistingOutput(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	if err := os.WriteFile(inputPath, []byte(validRunLogLine+"\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() input error = %v", err)
	}

	outputPath := filepath.Join(directory, "report.json")
	original := []byte("original report")
	if err := os.WriteFile(outputPath, original, 0o600); err != nil {
		t.Fatalf("os.WriteFile() output error = %v", err)
	}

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

	// #nosec G304 -- output создается тестом внутри t.TempDir
	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if !bytes.Equal(got, original) {
		t.Errorf("run() output = %q, want unchanged %q", got, original)
	}

	if !strings.Contains(stderr.String(), "ERROR:") {
		t.Errorf("run() stderr = %q, want error message", stderr.String())
	}
}
