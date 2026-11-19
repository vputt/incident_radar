package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type jsonReport struct {
	Files               []string           `json:"files"`
	TotalRequestsCount  uint64             `json:"totalRequestsCount"`
	ResponseSizeInBytes jsonResponseSize   `json:"responseSizeInBytes"`
	Resources           []jsonResource     `json:"resources"`
	ResponseCodes       []jsonResponseCode `json:"responseCodes"`
}

type jsonResponseSize struct {
	Average float64 `json:"average"`
	Max     uint64  `json:"max"`
	P95     float64 `json:"p95"`
}

type jsonResource struct {
	Resource string `json:"resource"`
	Count    uint64 `json:"count"`
}

type jsonResponseCode struct {
	Code  int    `json:"code"`
	Count uint64 `json:"count"`
}

func TestRunCreatesJSONReport(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	outputPath := filepath.Join(directory, "report.json")

	if err := os.WriteFile(inputPath, []byte(validRunLogLine+"\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	args := []string{
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	}

	var stderr bytes.Buffer
	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}

	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty output", stderr.String())
	}

	got := readJSONReport(t, outputPath)
	want := jsonReport{
		Files:              []string{inputPath},
		TotalRequestsCount: 1,
		ResponseSizeInBytes: jsonResponseSize{
			Average: 500,
			Max:     500,
			P95:     500,
		},
		Resources: []jsonResource{
			{Resource: "/api/orders/42", Count: 1},
		},
		ResponseCodes: []jsonResponseCode{
			{Code: 404, Count: 1},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON report = %+v, want %+v", got, want)
	}
}

func TestRunCreatesMarkdownReport(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "access.log")
	outputPath := filepath.Join(directory, "report.md")
	writeIntegrationLog(t, inputPath, validRunLogLine+"\n")

	args := []string{
		"--path", inputPath,
		"--format", "markdown",
		"--output", outputPath,
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty output", stderr.String())
	}

	// #nosec G304 -- output создается тестом внутри t.TempDir
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	reportText := string(content)
	wantFragments := []string{
		"# Incident Radar",
		"Total requests: **1**",
		"## Files",
		"## Response sizes",
		"| 500.00 | 500 | 500 |",
		"## Resources",
		"| /api/orders/42 | 1 |",
		"## Response codes",
		"| 404 | 1 |",
	}
	for _, fragment := range wantFragments {
		if !strings.Contains(reportText, fragment) {
			t.Errorf("Markdown report does not contain %q\nreport:\n%s", fragment, reportText)
		}
	}
}

func TestRunReportContainsResolvedSources(t *testing.T) {
	directory := t.TempDir()
	logsDirectory := filepath.Join(directory, "logs")
	if err := os.Mkdir(logsDirectory, 0o700); err != nil {
		t.Fatalf("os.Mkdir() error = %v", err)
	}

	firstPath := filepath.Join(logsDirectory, "a.log")
	secondPath := filepath.Join(logsDirectory, "b.log")
	writeIntegrationLog(t, secondPath, validRunLogLine+"\n")
	writeIntegrationLog(t, firstPath, validRunLogLine+"\n")

	outputPath := filepath.Join(directory, "report.json")
	args := []string{
		"--path", filepath.Join(logsDirectory, "*.log"),
		"--format", "json",
		"--output", outputPath,
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("run() stderr = %q, want empty output", stderr.String())
	}

	got := readJSONReport(t, outputPath)
	wantFiles := []string{firstPath, secondPath}
	if !reflect.DeepEqual(got.Files, wantFiles) {
		t.Errorf("JSON report Files = %q, want %q", got.Files, wantFiles)
	}
}

func TestRunMalformedLineStillCreatesReport(t *testing.T) {
	directory := t.TempDir()
	inputPath := filepath.Join(directory, "mixed.log")
	outputPath := filepath.Join(directory, "report.json")
	writeIntegrationLog(t, inputPath, "malformed line\n"+validRunLogLine+"\n")

	args := []string{
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}

	const wantWarning = "WARN: skipped malformed log line\n"
	if stderr.String() != wantWarning {
		t.Errorf("run() stderr = %q, want %q", stderr.String(), wantWarning)
	}

	got := readJSONReport(t, outputPath)
	if got.TotalRequestsCount != 1 {
		t.Errorf("JSON report TotalRequestsCount = %d, want 1", got.TotalRequestsCount)
	}
	if len(got.Resources) != 1 || got.Resources[0].Resource != "/api/orders/42" || got.Resources[0].Count != 1 {
		t.Errorf("JSON report Resources = %+v, want one /api/orders/42 request", got.Resources)
	}
}

func TestRunSourceErrorDoesNotCreateReport(t *testing.T) {
	directory := t.TempDir()
	outputPath := filepath.Join(directory, "report.json")
	args := []string{
		"--path", filepath.Join(directory, "missing.log"),
		"--format", "json",
		"--output", outputPath,
	}
	var stderr bytes.Buffer

	code := run(t.Context(), args, io.Discard, &stderr, &http.Client{})
	if code != exitUsageError {
		t.Errorf("run() code = %d, want %d", code, exitUsageError)
	}
	if !strings.Contains(stderr.String(), "ERROR:") || !strings.Contains(stderr.String(), "matched no files") {
		t.Errorf("run() stderr = %q, want missing source error", stderr.String())
	}

	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("os.Stat() error = %v, want %v", err, os.ErrNotExist)
	}
}

func readJSONReport(t *testing.T, path string) jsonReport {
	t.Helper()

	// #nosec G304 -- путь создается тестом внутри t.TempDir
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	var result jsonReport
	if err := json.Unmarshal(content, &result); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, content = %q", err, content)
	}

	return result
}

func writeIntegrationLog(t *testing.T, path, content string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
}
