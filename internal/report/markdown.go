package report

import (
	"net/http"
	"strconv"
	"strings"
)

type markdownRenderer struct{}

func (markdownRenderer) Render(data Data) ([]byte, error) {
	var builder strings.Builder

	builder.WriteString("# Incident Radar\n\n")
	writeTotalRequests(&builder, data.TotalRequestsCount)
	writeFiles(&builder, data.Files)
	writeResponseSizes(&builder, data.ResponseSizeInBytes)
	writeResources(&builder, data.Resources)
	writeResponseCodes(&builder, data.ResponseCodes)
	writeProtocols(&builder, data.Protocols)
	writeRequestsByWeekday(&builder, data.RequestsByWeekday)

	result := strings.TrimRight(builder.String(), "\n") + "\n"

	return []byte(result), nil
}

func writeTotalRequests(builder *strings.Builder, total uint64) {
	builder.WriteString("Total requests: **")
	builder.WriteString(strconv.FormatUint(total, 10))
	builder.WriteString("**\n\n")
}

func writeFiles(builder *strings.Builder, files []string) {
	builder.WriteString("## Files\n\n")
	builder.WriteString("| File |\n")
	builder.WriteString("|---|\n")

	for _, file := range files {
		writeMarkdownRow(builder, file)
	}

	builder.WriteByte('\n')
}

func writeResponseSizes(builder *strings.Builder, sizes ResponseSize) {
	builder.WriteString("## Response sizes\n\n")
	builder.WriteString("| Average | Max | P95 |\n")
	builder.WriteString("|---:|---:|---:|\n")

	average := sizes.Average.FixedString()
	maxSize := strconv.FormatUint(sizes.Max, 10)
	p95 := sizes.P95.String()
	writeMarkdownRow(builder, average, maxSize, p95)
	builder.WriteByte('\n')
}

func writeResources(builder *strings.Builder, resources []Resource) {
	builder.WriteString("## Resources\n\n")
	builder.WriteString("| Resource | Count |\n")
	builder.WriteString("|---|---:|\n")

	for _, resource := range resources {
		count := strconv.FormatUint(resource.Count, 10)
		writeMarkdownRow(builder, resource.Resource, count)
	}

	builder.WriteByte('\n')
}

func writeResponseCodes(builder *strings.Builder, codes []ResponseCode) {
	builder.WriteString("## Response codes\n\n")
	builder.WriteString("| Code | Count |\n")
	builder.WriteString("|---:|---:|\n")

	for _, code := range codes {
		status := strconv.Itoa(code.Code)
		count := strconv.FormatUint(code.Count, 10)

		if name := http.StatusText(code.Code); name != "" {
			status += " " + name
		}
		writeMarkdownRow(builder, status, count)
	}

	builder.WriteByte('\n')
}

func writeProtocols(builder *strings.Builder, protocols []string) {
	builder.WriteString("## Protocols\n\n")
	builder.WriteString("| Protocol |\n")
	builder.WriteString("|---|\n")

	for _, protocol := range protocols {
		writeMarkdownRow(builder, protocol)
	}

	builder.WriteByte('\n')
}

func writeRequestsByWeekday(builder *strings.Builder, weekdays [7]WeekdayRequests) {
	builder.WriteString("## Requests by weekday\n\n")
	builder.WriteString("| Weekday | Count |\n")
	builder.WriteString("|---|---:|\n")

	for _, weekday := range weekdays {
		writeMarkdownRow(builder, weekday.Weekday, strconv.FormatUint(weekday.Count, 10))
	}

	builder.WriteByte('\n')
}

func writeMarkdownRow(builder *strings.Builder, cells ...string) {
	builder.WriteByte('|')

	for _, cell := range cells {
		builder.WriteByte(' ')
		builder.WriteString(escapeMarkdownCell(cell))
		builder.WriteString(" |")
	}

	builder.WriteByte('\n')
}

func escapeMarkdownCell(cell string) string {
	cell = strings.ReplaceAll(cell, "\r\n", "\n")
	cell = strings.ReplaceAll(cell, "\r", "\n")

	var builder strings.Builder
	for _, symbol := range cell {
		switch symbol {
		case '\\':
			builder.WriteString("\\\\")
		case '|':
			builder.WriteString("\\|")
		case '\n':
			builder.WriteString("<br>")
		case '<':
			builder.WriteString("&lt;")
		case '>':
			builder.WriteString("&gt;")
		case '&':
			builder.WriteString("&amp;")
		case '*', '_', '`', '[', ']', '~':
			builder.WriteByte('\\')
			builder.WriteRune(symbol)
		default:
			builder.WriteRune(symbol)
		}
	}

	return builder.String()
}
