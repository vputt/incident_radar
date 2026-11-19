package report

import (
	"incidentradar/internal/stats"
	"strings"
	"testing"
)

func TestASCIIDocRendererRender(t *testing.T) {
	data := Data{
		Files:              []string{"file1.log", "file2.log"},
		TotalRequestsCount: 100,
		ResponseSizeInBytes: ResponseSize{
			Average: testDecimal(t, 200, 50),
			Max:     500,
			P95:     testDecimal(t, 400, 0),
		},
		Resources: []Resource{
			{Resource: "/api/v1/resource1", Count: 50},
			{Resource: "/api/v1/resource2", Count: 30},
		},
		ResponseCodes: []ResponseCode{
			{Code: 200, Count: 80},
			{Code: 404, Count: 20},
		},
		Protocols:         []string{"HTTP/1.1", "HTTP/2.0"},
		RequestsByWeekday: testWeekdayRequests(10, 20, 30, 40, 0, 0, 0),
	}

	got, err := (asciidocRenderer{}).Render(data)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	wantFragments := []string{
		"= Incident Radar\n\nTotal requests: *100*",
		"== Files\n\n[cols=\"1\", options=\"header\"]",
		"| file1.log\n\n| file2.log",
		"== Response sizes",
		"| 200.50\n| 500\n| 400",
		"== Resources",
		"| /api/v1/resource1\n| 50",
		"== Response codes",
		"| 200 OK\n| 80",
		"| 404 Not Found\n| 20",
		"== Protocols",
		"| HTTP/1.1",
		"== Requests by weekday",
		"| Monday\n| 10",
		"| Sunday\n| 0",
	}
	assertContainsFragments(t, string(got), wantFragments)

	if strings.Count(string(got), "|===") != 12 {
		t.Errorf("Render() table delimiters = %d, want 12", strings.Count(string(got), "|==="))
	}
	if !strings.HasSuffix(string(got), "\n") || strings.HasSuffix(string(got), "\n\n") {
		t.Errorf("Render() must end with exactly one newline: %q", got)
	}
}

func TestASCIIDocRendererRenderEmptyData(t *testing.T) {
	data := NewData(nil, stats.Result{})
	got, err := (asciidocRenderer{}).Render(data)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	assertContainsFragments(t, string(got), []string{
		"Total requests: *0*",
		"| 0.00\n| 0\n| 0",
	})
	for _, weekday := range []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"} {
		if !strings.Contains(string(got), "| "+weekday+"\n| 0") {
			t.Errorf("Render() empty report does not contain zero count for %s\nreport:\n%s", weekday, got)
		}
	}
}

func TestEscapeASCIIDocCell(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "table delimiter and backslash", value: `C:\logs\access|prod.log`, want: `C:\\logs\\access\|prod.log`},
		{name: "line endings", value: "first\r\nsecond\rthird\nfourth", want: "first + second + third + fourth"},
		{name: "AsciiDoc markup", value: "*_`[]#", want: "\\*\\_\\`\\[\\]\\#"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := escapeASCIIDocCell(tt.value); got != tt.want {
				t.Errorf("escapeASCIIDocCell() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriteASCIIDocResponseCodesUnknownStatus(t *testing.T) {
	var builder strings.Builder
	writeASCIIDocResponseCodes(&builder, []ResponseCode{{Code: 599, Count: 1}})

	if !strings.Contains(builder.String(), "| 599\n| 1") {
		t.Errorf("writeASCIIDocResponseCodes() = %q, want numeric unknown status", builder.String())
	}
}

func assertContainsFragments(t *testing.T, value string, fragments []string) {
	t.Helper()

	for _, fragment := range fragments {
		if !strings.Contains(value, fragment) {
			t.Errorf("value does not contain %q\nvalue:\n%s", fragment, value)
		}
	}
}
