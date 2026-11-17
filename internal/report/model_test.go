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
			Average: 200.5,
			Max:     500,
			P95:     400.0,
		},
		Resources: []stats.ResourceStats{
			{Resource: "/api/v1/resource1", Count: 50},
			{Resource: "/api/v1/resource2", Count: 30},
		},
		ResponseCodes: []stats.ResponseCodeStats{
			{Code: 200, Count: 80},
			{Code: 404, Count: 20},
		},
	}
	files := []string{"file1.log", "file2.log"}

	got := NewData(files, statistics)
	want := Data{
		Files:              []string{"file1.log", "file2.log"},
		TotalRequestsCount: 100,
		ResponseSizeInBytes: ResponseSize{
			Average: 200.5,
			Max:     500,
			P95:     400.0,
		},
		Resources: []Resource{
			{Resource: "/api/v1/resource1", Count: 50},
			{Resource: "/api/v1/resource2", Count: 30},
		},
		ResponseCodes: []ResponseCode{
			{Code: 200, Count: 80},
			{Code: 404, Count: 20},
		},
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
	}

	got := NewData(files, statistics)

	files[0] = "changed.log"
	statistics.Resources[0].Resource = "/changed"
	statistics.ResponseCodes[0].Code = 500

	if got.Files[0] != "first.log" {
		t.Error("NewData() Files changed through input slice")
	}

	if got.Resources[0].Resource != "/orders" {
		t.Error("NewData() Resources changed through input slice")
	}

	if got.ResponseCodes[0].Code != 200 {
		t.Error("NewData() ResponseCodes changed through input slice")
	}
}

func TestNewDataEmptyStatistics(t *testing.T) {
	got := NewData(nil, stats.Result{})
	want := Data{
		Files:              []string{},
		TotalRequestsCount: 0,
		ResponseSizeInBytes: ResponseSize{
			Average: 0,
			Max:     0,
			P95:     0,
		},
		Resources:     []Resource{},
		ResponseCodes: []ResponseCode{},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewData() with empty statistics = %+v, want %+v", got, want)
	}
}
