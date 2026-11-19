package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

type jsonReport struct {
	Files               []string               `json:"files"`
	TotalRequestsCount  uint64                 `json:"totalRequestsCount"`
	ResponseSizeInBytes jsonResponseSize       `json:"responseSizeInBytes"`
	Resources           []jsonResource         `json:"resources"`
	ResponseCodes       []jsonResponseCode     `json:"responseCodes"`
	Protocols           []string               `json:"protocols"`
	RequestsByWeekday   [7]jsonWeekdayRequests `json:"requestsByWeekday"`
}

type jsonResponseSize struct {
	Average json.Number `json:"average"`
	Max     uint64      `json:"max"`
	P95     json.Number `json:"p95"`
}

type jsonResource struct {
	Resource string `json:"resource"`
	Count    uint64 `json:"count"`
}

type jsonResponseCode struct {
	Code  int    `json:"code"`
	Count uint64 `json:"count"`
}

type jsonWeekdayRequests struct {
	Weekday string `json:"weekday"`
	Count   uint64 `json:"count"`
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
			Average: "500",
			Max:     500,
			P95:     "500",
		},
		Resources: []jsonResource{
			{Resource: "/api/orders/42", Count: 1},
		},
		ResponseCodes: []jsonResponseCode{
			{Code: 404, Count: 1},
		},
		Protocols:         []string{"HTTP/2.0"},
		RequestsByWeekday: jsonWeekdays(0, 0, 0, 0, 0, 0, 1),
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON report = %+v, want %+v", got, want)
	}
}

func TestRunRequestsByWeekdayIncludeOnlyFilteredRecords(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "weekdays.log")
	content := strings.Join([]string{
		`192.0.2.1 - - [02/Mar/2025:12:00:00 +0000] "GET /outside HTTP/1.1" 200 10 "-" "test"`,
		`192.0.2.1 - - [03/Mar/2025:12:00:00 +0000] "GET /monday HTTP/1.1" 200 20 "-" "test"`,
		`192.0.2.1 - - [03/Mar/2025:13:00:00 +0000] "GET /monday-again HTTP/1.1" 200 30 "-" "test"`,
		`192.0.2.1 - - [05/Mar/2025:12:00:00 +0000] "GET /wednesday HTTP/1.1" 200 40 "-" "test"`,
		`192.0.2.1 - - [10/Mar/2025:12:00:00 +0000] "GET /outside HTTP/1.1" 200 50 "-" "test"`,
	}, "\n") + "\n"
	writeIntegrationLog(t, inputPath, content)

	var jsonOutput bytes.Buffer
	var stderr bytes.Buffer
	args := []string{"--path", inputPath, "--from", "2025-03-03", "--to", "2025-03-09", "--format", "json"}
	if code := run(t.Context(), args, &jsonOutput, &stderr, &http.Client{}); code != exitSuccess {
		t.Fatalf("run() JSON code = %d, stderr = %q", code, stderr.String())
	}
	var jsonResult jsonReport
	if err := json.Unmarshal(jsonOutput.Bytes(), &jsonResult); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	want := jsonWeekdays(2, 0, 1, 0, 0, 0, 0)
	if jsonResult.RequestsByWeekday != want {
		t.Errorf("JSON RequestsByWeekday = %v, want %v", jsonResult.RequestsByWeekday, want)
	}

	var markdownOutput bytes.Buffer
	stderr.Reset()
	args[len(args)-1] = "markdown"
	if code := run(t.Context(), args, &markdownOutput, &stderr, &http.Client{}); code != exitSuccess {
		t.Fatalf("run() Markdown code = %d, stderr = %q", code, stderr.String())
	}
	for _, row := range []string{"| Monday | 2 |", "| Tuesday | 0 |", "| Wednesday | 1 |", "| Sunday | 0 |"} {
		if !strings.Contains(markdownOutput.String(), row) {
			t.Errorf("Markdown report does not contain %q: %s", row, markdownOutput.String())
		}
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
		"| 404 Not Found | 1 |",
		"## Protocols",
		"| HTTP/2.0 |",
	}
	for _, fragment := range wantFragments {
		if !strings.Contains(reportText, fragment) {
			t.Errorf("Markdown report does not contain %q\nreport:\n%s", fragment, reportText)
		}
	}
}

func TestRunWritesReportsToStdout(t *testing.T) {
	tests := []struct {
		name   string
		format string
		check  func(*testing.T, []byte)
	}{
		{
			name:   "JSON",
			format: "json",
			check: func(t *testing.T, content []byte) {
				t.Helper()

				var got jsonReport
				if err := json.Unmarshal(content, &got); err != nil {
					t.Fatalf("json.Unmarshal() error = %v, content = %q", err, content)
				}
				if got.TotalRequestsCount != 1 {
					t.Errorf("JSON report TotalRequestsCount = %d, want 1", got.TotalRequestsCount)
				}
			},
		},
		{
			name:   "Markdown",
			format: "markdown",
			check: func(t *testing.T, content []byte) {
				t.Helper()

				if !bytes.Contains(content, []byte("# Incident Radar")) || !bytes.Contains(content, []byte("| 404 Not Found | 1 |")) || !bytes.Contains(content, []byte("| HTTP/2.0 |")) {
					t.Errorf("Markdown stdout does not contain expected report: %s", content)
				}
			},
		},
		{
			name:   "AsciiDoc",
			format: "asciidoc",
			check: func(t *testing.T, content []byte) {
				t.Helper()

				if !bytes.Contains(content, []byte("= Incident Radar")) {
					t.Errorf("AsciiDoc stdout does not contain expected report: %s", content)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			directory := t.TempDir()
			inputPath := filepath.Join(directory, "access.log")
			writeIntegrationLog(t, inputPath, validRunLogLine+"\n")
			var stdout bytes.Buffer
			var stderr bytes.Buffer

			code := run(t.Context(), []string{"--path", inputPath, "--format", tt.format}, &stdout, &stderr, &http.Client{})
			if code != exitSuccess {
				t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("run() stderr = %q, want empty output", stderr.String())
			}

			tt.check(t, stdout.Bytes())

			entries, err := os.ReadDir(directory)
			if err != nil {
				t.Fatalf("os.ReadDir() error = %v", err)
			}
			if len(entries) != 1 || entries[0].Name() != "access.log" {
				t.Errorf("output files = %v, want only access.log", entries)
			}
		})
	}
}

func TestRunStdoutKeepsWarningsInStderr(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "mixed.log")
	writeIntegrationLog(t, inputPath, "malformed line\n"+validRunLogLine+"\n")
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	code := run(t.Context(), []string{"--path", inputPath}, &stdout, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}
	if stderr.String() != "WARN: skipped malformed log line\n" {
		t.Errorf("run() stderr = %q, want malformed line warning", stderr.String())
	}

	var got jsonReport
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, stdout = %q", err, stdout.String())
	}
	if got.TotalRequestsCount != 1 {
		t.Errorf("JSON report TotalRequestsCount = %d, want 1", got.TotalRequestsCount)
	}
}

func TestRunProtocolsIncludeOnlyFilteredRecords(t *testing.T) {
	inputPath := filepath.Join(t.TempDir(), "protocols.log")
	content := strings.Join([]string{
		`192.0.2.1 - - [01/Mar/2025:12:00:00 +0000] "GET /outside HTTP/1.0" 200 10 "-" "test"`,
		`192.0.2.1 - - [02/Mar/2025:12:00:00 +0000] "GET /first HTTP/2.0" 200 20 "-" "test"`,
		`192.0.2.1 - - [02/Mar/2025:13:00:00 +0000] "GET /second HTTP/2.0" 200 30 "-" "test"`,
		`192.0.2.1 - - [03/Mar/2025:12:00:00 +0000] "GET /third HTTP/1.1" 200 40 "-" "test"`,
	}, "\n") + "\n"
	writeIntegrationLog(t, inputPath, content)
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	args := []string{"--path", inputPath, "--from", "2025-03-02", "--to", "2025-03-03"}
	code := run(t.Context(), args, &stdout, &stderr, &http.Client{})
	if code != exitSuccess {
		t.Fatalf("run() code = %d, want %d, stderr = %q", code, exitSuccess, stderr.String())
	}

	var got jsonReport
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, stdout = %q", err, stdout.String())
	}
	want := []string{"HTTP/1.1", "HTTP/2.0"}
	if !reflect.DeepEqual(got.Protocols, want) {
		t.Errorf("JSON report Protocols = %v, want %v", got.Protocols, want)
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

func TestRunReportsPreserveLargeNumbers(t *testing.T) {
	const (
		firstInexactFloatInteger = uint64(1)<<53 + 1
		largeAverageBase         = uint64(1) << 47
		maxResponseSize          = ^uint64(0)
	)

	tests := []struct {
		name            string
		sizes           []uint64
		average         string
		markdownAverage string
		max             uint64
		p95             string
	}{
		{name: "integer above float64 precision", sizes: []uint64{firstInexactFloatInteger}, average: "9007199254740993", markdownAverage: "9007199254740993.00", max: firstInexactFloatInteger, p95: "9007199254740993"},
		{name: "maximum uint64", sizes: []uint64{maxResponseSize}, average: "18446744073709551615", markdownAverage: "18446744073709551615.00", max: maxResponseSize, p95: "18446744073709551615"},
		{name: "large average hundredths", sizes: []uint64{largeAverageBase, largeAverageBase, largeAverageBase + 1}, average: "140737488355328.33", markdownAverage: "140737488355328.33", max: largeAverageBase + 1, p95: "140737488355329"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			directory := t.TempDir()
			inputPath := filepath.Join(directory, "access.log")
			var content strings.Builder
			for _, size := range tt.sizes {
				fmt.Fprintf(&content, "192.0.2.1 - - [01/Mar/2025:12:00:00 +0000] \"GET /large HTTP/1.1\" 200 %d \"-\" \"test\"\n", size)
			}
			writeIntegrationLog(t, inputPath, content.String())
			for _, format := range []string{"json", "markdown"} {
				t.Run(format, func(t *testing.T) {
					extension := ".json"
					if format == "markdown" {
						extension = ".md"
					}
					outputPath := filepath.Join(directory, "report"+extension)
					var stderr bytes.Buffer
					code := run(t.Context(), []string{"--path", inputPath, "--format", format, "--output", outputPath}, io.Discard, &stderr, &http.Client{})
					if code != exitSuccess {
						t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
					}
					if stderr.Len() != 0 {
						t.Errorf("run() stderr = %q, want empty output", stderr.String())
					}
					if format == "json" {
						got := readJSONReport(t, outputPath)
						want := jsonResponseSize{Average: json.Number(tt.average), Max: tt.max, P95: json.Number(tt.p95)}
						if got.ResponseSizeInBytes != want {
							t.Errorf("response sizes = %+v, want %+v", got.ResponseSizeInBytes, want)
						}
						return
					}
					// #nosec G304 -- output создается тестом внутри t.TempDir
					body, err := os.ReadFile(outputPath)
					if err != nil {
						t.Fatalf("os.ReadFile() error = %v", err)
					}
					wantFragment := fmt.Sprintf("| %s | %d | %s |", tt.markdownAverage, tt.max, tt.p95)
					if !strings.Contains(string(body), wantFragment) {
						t.Errorf("%s report does not contain %q: %s", format, wantFragment, body)
					}
				})
			}
		})
	}
}

func TestRunRejectsOutputBeforeReadingSource(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, validRunLogLine+"\n")
	}))
	t.Cleanup(server.Close)
	directory := t.TempDir()
	existing := filepath.Join(directory, "existing.json")
	writeIntegrationLog(t, existing, "original")
	for _, output := range []string{existing, filepath.Join(directory, "missing", "report.json"), filepath.Join(existing, "report.json")} {
		t.Run(output, func(t *testing.T) {
			var stderr bytes.Buffer
			code := run(t.Context(), []string{"--path", server.URL + "/access.log", "--output", output}, io.Discard, &stderr, server.Client())
			if code != exitUsageError {
				t.Errorf("run() code = %d, want %d", code, exitUsageError)
			}
			if !strings.Contains(stderr.String(), "invalid output") {
				t.Errorf("run() stderr = %q, want invalid output", stderr.String())
			}
			if got := requests.Load(); got != 0 {
				t.Errorf("run() made %d HTTP requests before rejecting output", got)
			}
		})
	}
}

func TestRunRejectsExplicitEmptyDates(t *testing.T) {
	input := createLogFile(t, validRunLogLine+"\n")
	for _, flag := range []string{"--from=", "--to="} {
		t.Run(flag, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "report.json")
			var stderr bytes.Buffer
			code := run(t.Context(), []string{"--path", input, "--output", output, flag}, io.Discard, &stderr, &http.Client{})
			if code != exitUsageError {
				t.Errorf("run() code = %d, want %d", code, exitUsageError)
			}
			if !strings.Contains(stderr.String(), "date must not be empty") {
				t.Errorf("run() stderr = %q, want empty date error", stderr.String())
			}
			if _, err := os.Lstat(output); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("output Lstat() error = %v, want %v", err, os.ErrNotExist)
			}
		})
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

func jsonWeekdays(counts ...uint64) [7]jsonWeekdayRequests {
	weekdays := [...]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	var result [7]jsonWeekdayRequests
	for i, weekday := range weekdays {
		result[i] = jsonWeekdayRequests{Weekday: weekday, Count: counts[i]}
	}
	return result
}
