package report

import (
	"incidentradar/internal/stats"
	"strings"
	"testing"
)

func TestMarkdownRendererRender(t *testing.T) {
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

	renderer := markdownRenderer{}
	got, err := renderer.Render(data)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	const want = `# Incident Radar

Total requests: **100**

## Files

| File |
|---|
| file1.log |
| file2.log |

## Response sizes

| Average | Max | P95 |
|---:|---:|---:|
| 200.50 | 500 | 400 |

## Resources

| Resource | Count |
|---|---:|
| /api/v1/resource1 | 50 |
| /api/v1/resource2 | 30 |

## Response codes

| Code | Count |
|---:|---:|
| 200 OK | 80 |
| 404 Not Found | 20 |

## Protocols

| Protocol |
|---|
| HTTP/1.1 |
| HTTP/2.0 |

## Requests by weekday

| Weekday | Count |
|---|---:|
| Monday | 10 |
| Tuesday | 20 |
| Wednesday | 30 |
| Thursday | 40 |
| Friday | 0 |
| Saturday | 0 |
| Sunday | 0 |
`

	if string(got) != want {
		t.Errorf("Render() = %q, want %q", got, want)
	}
}

func TestMarkdownRendererRenderEmptyData(t *testing.T) {
	renderer := markdownRenderer{}

	got, err := renderer.Render(NewData(nil, stats.Result{}))
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	const want = `# Incident Radar

Total requests: **0**

## Files

| File |
|---|

## Response sizes

| Average | Max | P95 |
|---:|---:|---:|
| 0.00 | 0 | 0 |

## Resources

| Resource | Count |
|---|---:|

## Response codes

| Code | Count |
|---:|---:|

## Protocols

| Protocol |
|---|

## Requests by weekday

| Weekday | Count |
|---|---:|
| Monday | 0 |
| Tuesday | 0 |
| Wednesday | 0 |
| Thursday | 0 |
| Friday | 0 |
| Saturday | 0 |
| Sunday | 0 |
`

	if string(got) != want {
		t.Errorf("Render() = %q, want %q", got, want)
	}
}

func TestWriteResponseCodesUnknownStatus(t *testing.T) {
	var builder strings.Builder

	writeResponseCodes(&builder, []ResponseCode{{Code: 599, Count: 1}})

	const want = `## Response codes

| Code | Count |
|---:|---:|
| 599 | 1 |

`
	if builder.String() != want {
		t.Errorf("writeResponseCodes() = %q, want %q", builder.String(), want)
	}
}

func TestEscapeMarkdownCell(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "table delimiter and backslash",
			value: `C:\logs\access|prod.log`,
			want:  `C:\\logs\\access\|prod.log`,
		},
		{
			name:  "line endings",
			value: "first\r\nsecond\rthird\nfourth",
			want:  "first<br>second<br>third<br>fourth",
		},
		{
			name:  "HTML",
			value: `<script>&`,
			want:  `&lt;script&gt;&amp;`,
		},
		{
			name:  "Markdown",
			value: "*_`[]~",
			want:  "\\*\\_\\`\\[\\]\\~",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeMarkdownCell(tt.value)
			if got != tt.want {
				t.Errorf("escapeMarkdownCell() = %q, want %q", got, tt.want)
			}
		})
	}
}
