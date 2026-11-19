package report

import (
	"net/http"
	"strconv"
	"strings"
)

type asciidocRenderer struct{}

func (asciidocRenderer) Render(data Data) ([]byte, error) {
	var builder strings.Builder

	builder.WriteString("= Incident Radar\n\n")
	builder.WriteString("Total requests: *")
	builder.WriteString(strconv.FormatUint(data.TotalRequestsCount, 10))
	builder.WriteString("*\n\n")
	writeASCIIDocFiles(&builder, data.Files)
	writeASCIIDocResponseSizes(&builder, data.ResponseSizeInBytes)
	writeASCIIDocResources(&builder, data.Resources)
	writeASCIIDocResponseCodes(&builder, data.ResponseCodes)
	writeASCIIDocProtocols(&builder, data.Protocols)
	writeASCIIDocRequestsByWeekday(&builder, data.RequestsByWeekday)

	return []byte(strings.TrimRight(builder.String(), "\n") + "\n"), nil
}

func writeASCIIDocFiles(builder *strings.Builder, files []string) {
	writeASCIIDocTableStart(builder, "Files", "1", "File")
	for _, file := range files {
		writeASCIIDocRow(builder, file)
	}
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocResponseSizes(builder *strings.Builder, sizes ResponseSize) {
	writeASCIIDocTableStart(builder, "Response sizes", "1,1,1", "Average", "Max", "P95")
	writeASCIIDocRow(builder, sizes.Average.FixedString(), strconv.FormatUint(sizes.Max, 10), sizes.P95.String())
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocResources(builder *strings.Builder, resources []Resource) {
	writeASCIIDocTableStart(builder, "Resources", "3,1", "Resource", "Count")
	for _, resource := range resources {
		writeASCIIDocRow(builder, resource.Resource, strconv.FormatUint(resource.Count, 10))
	}
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocResponseCodes(builder *strings.Builder, codes []ResponseCode) {
	writeASCIIDocTableStart(builder, "Response codes", "3,1", "Code", "Count")
	for _, code := range codes {
		status := strconv.Itoa(code.Code)
		if name := http.StatusText(code.Code); name != "" {
			status += " " + name
		}
		writeASCIIDocRow(builder, status, strconv.FormatUint(code.Count, 10))
	}
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocProtocols(builder *strings.Builder, protocols []string) {
	writeASCIIDocTableStart(builder, "Protocols", "1", "Protocol")
	for _, protocol := range protocols {
		writeASCIIDocRow(builder, protocol)
	}
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocRequestsByWeekday(builder *strings.Builder, weekdays [7]WeekdayRequests) {
	writeASCIIDocTableStart(builder, "Requests by weekday", "3,1", "Weekday", "Count")
	for _, weekday := range weekdays {
		writeASCIIDocRow(builder, weekday.Weekday, strconv.FormatUint(weekday.Count, 10))
	}
	writeASCIIDocTableEnd(builder)
}

func writeASCIIDocTableStart(builder *strings.Builder, title, columns string, headers ...string) {
	builder.WriteString("== ")
	builder.WriteString(title)
	builder.WriteString("\n\n[cols=\"")
	builder.WriteString(columns)
	builder.WriteString("\", options=\"header\"]\n|===\n")
	writeASCIIDocRow(builder, headers...)
}

func writeASCIIDocTableEnd(builder *strings.Builder) {
	builder.WriteString("|===\n\n")
}

func writeASCIIDocRow(builder *strings.Builder, cells ...string) {
	for _, cell := range cells {
		builder.WriteString("| ")
		builder.WriteString(escapeASCIIDocCell(cell))
		builder.WriteByte('\n')
	}
	builder.WriteByte('\n')
}

func escapeASCIIDocCell(cell string) string {
	cell = strings.ReplaceAll(cell, "\r\n", "\n")
	cell = strings.ReplaceAll(cell, "\r", "\n")

	var builder strings.Builder
	for _, symbol := range cell {
		switch symbol {
		case '\\', '|', '*', '_', '`', '[', ']', '#':
			builder.WriteByte('\\')
			builder.WriteRune(symbol)
		case '\n':
			builder.WriteString(" + ")
		default:
			builder.WriteRune(symbol)
		}
	}

	return builder.String()
}
