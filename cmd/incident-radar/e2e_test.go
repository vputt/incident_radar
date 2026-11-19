package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestIncidentRadarBinary(t *testing.T) {
	binaryPath := buildBinary(t)

	t.Run("creates JSON report", func(t *testing.T) {
		testBinaryCreatesJSONReport(t, binaryPath)
	})

	t.Run("creates Markdown report", func(t *testing.T) {
		testBinaryCreatesMarkdownReport(t, binaryPath)
	})

	t.Run("writes JSON report to stdout", func(t *testing.T) {
		testBinaryWritesJSONReportToStdout(t, binaryPath)
	})

	t.Run("rejects missing path", func(t *testing.T) {
		testBinaryMissingPathExitCode(t, binaryPath)
	})

	t.Run("does not overwrite output", func(t *testing.T) {
		testBinaryDoesNotOverwriteOutput(t, binaryPath)
	})
}

func testBinaryWritesJSONReportToStdout(t *testing.T, binaryPath string) {
	t.Helper()

	inputPath := createLogFile(t, validRunLogLine+"\n")
	stdout, stderr, code := runBinary(t, binaryPath, "--path", inputPath, "--format", "json")

	if code != exitSuccess {
		t.Fatalf("incident-radar code = %d, want %d, stderr = %q", code, exitSuccess, stderr)
	}
	if stderr != "" {
		t.Errorf("incident-radar stderr = %q, want empty output", stderr)
	}

	var got jsonReport
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, stdout = %q", err, stdout)
	}
	if got.TotalRequestsCount != 1 {
		t.Errorf("report TotalRequestsCount = %d, want 1", got.TotalRequestsCount)
	}
}

func testBinaryCreatesJSONReport(t *testing.T, binaryPath string) {
	t.Helper()

	directory := t.TempDir()
	inputPath := createLogFile(t, validRunLogLine+"\n")
	outputPath := filepath.Join(directory, "report.json")

	stdout, stderr, code := runBinary(
		t,
		binaryPath,
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	)

	if code != exitSuccess {
		t.Fatalf("incident-radar code = %d, want %d, stderr = %q", code, exitSuccess, stderr)
	}

	if stdout != "" {
		t.Errorf("incident-radar stdout = %q, want empty output", stdout)
	}

	if stderr != "" {
		t.Errorf("incident-radar stderr = %q, want empty output", stderr)
	}

	// #nosec G304 -- output создается тестом внутри t.TempDir
	body, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	var got jsonReport
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v, body = %q", err, body)
	}

	if got.TotalRequestsCount != 1 {
		t.Errorf("report TotalRequestsCount = %d, want 1", got.TotalRequestsCount)
	}

	if got.ResponseSizeInBytes.Average != "500" || got.ResponseSizeInBytes.Max != 500 || got.ResponseSizeInBytes.P95 != "500" {
		t.Errorf("report ResponseSizeInBytes = %+v, want all values equal to 500", got.ResponseSizeInBytes)
	}

	if !slices.Equal(got.Files, []string{inputPath}) {
		t.Errorf("report Files = %q, want [%q]", got.Files, inputPath)
	}

	if len(got.Resources) != 1 || got.Resources[0] != (jsonResource{Resource: "/api/orders/42", Count: 1}) {
		t.Errorf("report Resources = %+v, want resource /api/orders/42 with count 1", got.Resources)
	}

	if len(got.ResponseCodes) != 1 || got.ResponseCodes[0] != (jsonResponseCode{Code: 404, Count: 1}) {
		t.Errorf("report ResponseCodes = %+v, want code 404 with count 1", got.ResponseCodes)
	}

	if !slices.Equal(got.Protocols, []string{"HTTP/2.0"}) {
		t.Errorf("report Protocols = %v, want [HTTP/2.0]", got.Protocols)
	}

	if got.RequestsByWeekday != jsonWeekdays(0, 0, 0, 0, 0, 0, 1) {
		t.Errorf("report RequestsByWeekday = %v, want one Sunday request", got.RequestsByWeekday)
	}
}

func testBinaryCreatesMarkdownReport(t *testing.T, binaryPath string) {
	t.Helper()

	directory := t.TempDir()
	inputPath := createLogFile(t, validRunLogLine+"\n")
	outputPath := filepath.Join(directory, "report.md")

	stdout, stderr, code := runBinary(
		t,
		binaryPath,
		"--path", inputPath,
		"--format", "markdown",
		"--output", outputPath,
	)

	if code != exitSuccess {
		t.Fatalf("incident-radar code = %d, want %d, stderr = %q", code, exitSuccess, stderr)
	}

	if stdout != "" {
		t.Errorf("incident-radar stdout = %q, want empty output", stdout)
	}

	if stderr != "" {
		t.Errorf("incident-radar stderr = %q, want empty output", stderr)
	}

	// #nosec G304 -- output создается тестом внутри t.TempDir
	body, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	reportBody := string(body)
	wantFragments := []string{
		"# Incident Radar\n",
		"Total requests: **1**",
		"## Files",
		"access.log",
		"## Response sizes",
		"| 500.00 | 500 | 500 |",
		"## Resources",
		"| /api/orders/42 | 1 |",
		"## Response codes",
		"| 404 Not Found | 1 |",
		"## Protocols",
		"| HTTP/2.0 |",
		"## Requests by weekday",
		"| Sunday | 1 |",
	}

	for _, fragment := range wantFragments {
		if !strings.Contains(reportBody, fragment) {
			t.Errorf("Markdown report does not contain %q, body = %q", fragment, reportBody)
		}
	}
}

func testBinaryMissingPathExitCode(t *testing.T, binaryPath string) {
	t.Helper()

	directory := t.TempDir()
	outputPath := filepath.Join(directory, "report.json")

	stdout, stderr, code := runBinary(
		t,
		binaryPath,
		"--format", "json",
		"--output", outputPath,
	)

	if code != exitUsageError {
		t.Fatalf("incident-radar code = %d, want %d, stderr = %q", code, exitUsageError, stderr)
	}

	if stdout != "" {
		t.Errorf("incident-radar stdout = %q, want empty output", stdout)
	}

	if !strings.Contains(stderr, "ERROR:") || !strings.Contains(stderr, "--path is required") {
		t.Errorf("incident-radar stderr = %q, want missing --path error", stderr)
	}

	if _, err := os.Stat(outputPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("os.Stat() error = %v, want %v", err, os.ErrNotExist)
	}
}

func testBinaryDoesNotOverwriteOutput(t *testing.T, binaryPath string) {
	t.Helper()

	inputPath := createLogFile(t, validRunLogLine+"\n")
	outputPath := filepath.Join(t.TempDir(), "report.json")
	const originalOutput = "existing report must stay unchanged\n"

	if err := os.WriteFile(outputPath, []byte(originalOutput), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	stdout, stderr, code := runBinary(
		t,
		binaryPath,
		"--path", inputPath,
		"--format", "json",
		"--output", outputPath,
	)

	if code != exitUsageError {
		t.Fatalf("incident-radar code = %d, want %d, stderr = %q", code, exitUsageError, stderr)
	}

	if stdout != "" {
		t.Errorf("incident-radar stdout = %q, want empty output", stdout)
	}

	if !strings.Contains(stderr, "ERROR:") || !strings.Contains(stderr, "invalid output") {
		t.Errorf("incident-radar stderr = %q, want existing output error", stderr)
	}

	// #nosec G304 -- output создается тестом внутри t.TempDir
	body, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	if string(body) != originalOutput {
		t.Errorf("output file = %q, want unchanged %q", body, originalOutput)
	}
}

func buildBinary(t *testing.T) string {
	t.Helper()

	binaryName := "incident-radar"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}

	binaryPath := filepath.Join(t.TempDir(), binaryName)
	// #nosec G204 -- команда фиксирована, меняется только путь внутри t.TempDir
	command := exec.CommandContext(t.Context(), "go", "build", "-o", binaryPath, ".")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("go build error = %v, output = %s", err, output)
	}

	return binaryPath
}

func createLogFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	return path
}

func runBinary(t *testing.T, binaryPath string, args ...string) (string, string, int) {
	t.Helper()

	// #nosec G204 -- бинарник собран тестом, аргументы заданы тестовыми сценариями
	command := exec.CommandContext(t.Context(), binaryPath, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr

	err := command.Run()
	if err == nil {
		return stdout.String(), stderr.String(), exitSuccess
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return stdout.String(), stderr.String(), exitErr.ExitCode()
	}

	t.Fatalf("start incident-radar error = %v", err)

	return "", "", exitInternalError
}
