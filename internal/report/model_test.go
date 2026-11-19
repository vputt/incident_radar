package report

import (
	"incidentradar/internal/stats"
	"reflect"
	"testing"
)

func TestNewData(t *testing.T) {
	statistics := stats.Result{
		TotalRequests: 100,
		ResponseSize: stats.ResponseSizeStats{
			Average: testDecimal(t, 200, 50),
			Max:     500,
			P95:     testDecimal(t, 400, 0),
		},
		Resources: []stats.ResourceStats{
			{Resource: "/api/v1/resource1", Count: 50},
			{Resource: "/api/v1/resource2", Count: 30},
		},
		ResponseCodes: []stats.ResponseCodeStats{
			{Code: 200, Count: 80},
			{Code: 404, Count: 20},
		},
		Protocols: []string{"HTTP/1.1", "HTTP/2.0"},
		RequestsByWeekday: [7]stats.WeekdayStats{
			{Weekday: "Monday", Count: 10},
			{Weekday: "Tuesday", Count: 20},
			{Weekday: "Wednesday", Count: 30},
			{Weekday: "Thursday", Count: 40},
			{Weekday: "Friday", Count: 0},
			{Weekday: "Saturday", Count: 0},
			{Weekday: "Sunday", Count: 0},
		},
	}
	files := []string{"file1.log", "file2.log"}

	got := NewData(files, statistics)
	want := Data{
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

	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewData() = %+v, want %+v", got, want)
	}
}

func TestNewDataCopiesInputSlices(t *testing.T) {
	files := []string{"first.log"}
	statistics := stats.Result{
		Resources: []stats.ResourceStats{
			{Resource: "/orders", Count: 10},
		},
		ResponseCodes: []stats.ResponseCodeStats{
			{Code: 200, Count: 10},
		},
		Protocols:         []string{"HTTP/1.1"},
		RequestsByWeekday: [7]stats.WeekdayStats{{Weekday: "Monday", Count: 10}},
	}

	got := NewData(files, statistics)

	files[0] = "changed.log"
	statistics.Resources[0].Resource = "/changed"
	statistics.ResponseCodes[0].Code = 500
	statistics.Protocols[0] = "changed"
	statistics.RequestsByWeekday[0].Count = 999

	if got.Files[0] != "first.log" {
		t.Error("NewData() Files changed through input slice")
	}

	if got.Resources[0].Resource != "/orders" {
		t.Error("NewData() Resources changed through input slice")
	}

	if got.ResponseCodes[0].Code != 200 {
		t.Error("NewData() ResponseCodes changed through input slice")
	}

	if got.Protocols[0] != "HTTP/1.1" {
		t.Error("NewData() Protocols changed through input slice")
	}

	if got.RequestsByWeekday[0].Count != 10 {
		t.Error("NewData() RequestsByWeekday changed through input array")
	}
}

func TestNewDataEmptyStatistics(t *testing.T) {
	got := NewData(nil, stats.Result{})
	want := Data{
		Files:              []string{},
		TotalRequestsCount: 0,
		ResponseSizeInBytes: ResponseSize{
			Average: stats.Decimal{},
			Max:     0,
			P95:     stats.Decimal{},
		},
		Resources:         []Resource{},
		ResponseCodes:     []ResponseCode{},
		Protocols:         []string{},
		RequestsByWeekday: testWeekdayRequests(0, 0, 0, 0, 0, 0, 0),
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewData() with empty statistics = %+v, want %+v", got, want)
	}
}

func testDecimal(t *testing.T, whole uint64, hundredths uint8) stats.Decimal {
	t.Helper()

	value, err := stats.NewDecimal(whole, hundredths)
	if err != nil {
		t.Fatalf("NewDecimal() error = %v", err)
	}
	return value
}

func testWeekdayRequests(counts ...uint64) [7]WeekdayRequests {
	weekdays := [...]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	var result [7]WeekdayRequests
	for i, weekday := range weekdays {
		result[i] = WeekdayRequests{Weekday: weekday, Count: counts[i]}
	}
	return result
}
