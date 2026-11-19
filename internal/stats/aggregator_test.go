package stats

import (
	"incidentradar/internal/nginx"
	"maps"
	"math/big"
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestAggregatorAdd(t *testing.T) {
	aggregator := NewAggregator()
	records := []nginx.LogRecord{
		{Status: 200, Resource: "/api/orders", ResponseSize: 0},
		{Status: 200, Resource: "/api/orders", ResponseSize: 200},
		{Status: 404, Resource: "/api/orders/42", ResponseSize: 500},
	}

	for _, record := range records {
		aggregator.Add(record)
	}

	if aggregator.totalRequests != 3 {
		t.Errorf("Aggregator totalRequests = %d, want 3", aggregator.totalRequests)
	}

	wantResponseCodes := map[int]uint64{200: 2, 404: 1}
	if !maps.Equal(aggregator.responseCodes, wantResponseCodes) {
		t.Errorf("Aggregator responseCodes = %v, want %v", aggregator.responseCodes, wantResponseCodes)
	}

	wantResources := map[string]uint64{"/api/orders": 2, "/api/orders/42": 1}
	if !maps.Equal(aggregator.resourceCounts, wantResources) {
		t.Errorf("Aggregator resourceCounts = %v, want %v", aggregator.resourceCounts, wantResources)
	}

	if aggregator.responseSizeSum.String() != "700" {
		t.Errorf("Aggregator responseSizeSum = %s, want 700", aggregator.responseSizeSum.String())
	}

	if aggregator.maxResponseSize != 500 {
		t.Errorf("Aggregator maxResponseSize = %d, want 500", aggregator.maxResponseSize)
	}

	if got := aggregator.percentiles.P95(); got != (Decimal{whole: 500}) {
		t.Errorf("Aggregator p95 = %v, want 500", got)
	}
}

func TestAggregatorResult(t *testing.T) {
	aggregator := NewAggregator()
	records := []nginx.LogRecord{
		{Status: 500, Resource: "/internal", ResponseSize: 101},
		{Status: 200, Resource: "/api/orders", ResponseSize: 100},
		{Status: 404, Resource: "/api/orders/42", ResponseSize: 101},
		{Status: 200, Resource: "/api/orders", ResponseSize: 100},
		{Status: 500, Resource: "/internal", ResponseSize: 101},
	}
	for _, record := range records {
		aggregator.Add(record)
	}

	got := aggregator.Result()
	if got.TotalRequests != 5 {
		t.Errorf("Result.TotalRequests = %d, want 5", got.TotalRequests)
	}

	wantResponseSize := ResponseSizeStats{
		Average: Decimal{whole: 100, hundredths: 60},
		Max:     101,
		P95:     Decimal{whole: 101},
	}
	if got.ResponseSize != wantResponseSize {
		t.Errorf("Result.ResponseSize = %+v, want %+v", got.ResponseSize, wantResponseSize)
	}

	wantResponseCodes := []ResponseCodeStats{
		{Code: 200, Count: 2},
		{Code: 404, Count: 1},
		{Code: 500, Count: 2},
	}
	if !slices.Equal(got.ResponseCodes, wantResponseCodes) {
		t.Errorf("Result.ResponseCodes = %v, want %v", got.ResponseCodes, wantResponseCodes)
	}

	wantResources := []ResourceStats{
		{Resource: "/api/orders", Count: 2},
		{Resource: "/internal", Count: 2},
		{Resource: "/api/orders/42", Count: 1},
	}
	if !slices.Equal(got.Resources, wantResources) {
		t.Errorf("Result.Resources = %v, want %v", got.Resources, wantResources)
	}
}

func TestAggregatorResultEmpty(t *testing.T) {
	got := NewAggregator().Result()

	if got.TotalRequests != 0 {
		t.Errorf("Result.TotalRequests = %d, want 0", got.TotalRequests)
	}

	if got.ResponseSize != (ResponseSizeStats{}) {
		t.Errorf("Result.ResponseSize = %+v, want zero value", got.ResponseSize)
	}

	if got.Resources == nil || len(got.Resources) != 0 {
		t.Errorf("Result.Resources = %v, want empty non-nil slice", got.Resources)
	}

	if got.ResponseCodes == nil || len(got.ResponseCodes) != 0 {
		t.Errorf("Result.ResponseCodes = %v, want empty non-nil slice", got.ResponseCodes)
	}
}

func TestAggregatorResultRoundsAverageHalfUp(t *testing.T) {
	aggregator := NewAggregator()
	for range 199 {
		aggregator.Add(nginx.LogRecord{ResponseSize: 1})
	}
	aggregator.Add(nginx.LogRecord{ResponseSize: 4})

	if got := aggregator.Result().ResponseSize.Average; got != (Decimal{whole: 1, hundredths: 2}) {
		t.Errorf("Result.ResponseSize.Average = %v, want 1.02", got)
	}
}

func TestAggregatorResponseSizeSumDoesNotOverflow(t *testing.T) {
	aggregator := NewAggregator()
	aggregator.Add(nginx.LogRecord{ResponseSize: ^uint64(0)})
	aggregator.Add(nginx.LogRecord{ResponseSize: 1})

	wantSum := new(big.Int).Lsh(big.NewInt(1), 64)
	if aggregator.responseSizeSum.Cmp(wantSum) != 0 {
		t.Errorf("Aggregator responseSizeSum = %s, want %s", aggregator.responseSizeSum.String(), wantSum.String())
	}

	wantAverage := Decimal{whole: uint64(1) << 63}
	if got := aggregator.Result().ResponseSize.Average; got != wantAverage {
		t.Errorf("Result.ResponseSize.Average = %v, want %v", got, wantAverage)
	}
}

func TestAggregatorPreservesLargeSizes(t *testing.T) {
	for _, size := range []uint64{(1 << 53) + 1, ^uint64(0)} {
		aggregator := NewAggregator()
		aggregator.Add(nginx.LogRecord{ResponseSize: size})
		got := aggregator.Result().ResponseSize
		want := Decimal{whole: size}
		if got.Average != want || got.P95 != want || got.Max != size {
			t.Errorf("size %d: ResponseSize = %+v, want all values equal to input", size, got)
		}
	}
}

func TestAggregatorPreservesLargeAverageHundredths(t *testing.T) {
	aggregator := NewAggregator()
	const base = uint64(1) << 47
	for _, size := range []uint64{base, base, base + 1} {
		aggregator.Add(nginx.LogRecord{ResponseSize: size})
	}

	want := Decimal{whole: base, hundredths: 33}
	if got := aggregator.Result().ResponseSize.Average; got != want {
		t.Errorf("Result.ResponseSize.Average = %s, want %s", got, want)
	}
}

func TestAggregatorDoesNotRetainSourceLine(t *testing.T) {
	aggregator := NewAggregator()
	for range 2 {
		line := `192.0.2.1 - - [01/Mar/2025:12:00:00 +0000] "GET /short HTTP/1.1" 200 10 "-" "` + strings.Repeat("x", 8192) + `"`
		record, err := nginx.Parse(line)
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		aggregator.Add(record)

		for resource := range aggregator.resourceCounts {
			// Проверяем независимость памяти без изменения строк или измерения heap
			// #nosec G103 -- только сравниваем адреса байтов через unsafe.StringData, память не изменяется
			if unsafe.StringData(resource) == unsafe.StringData(record.Resource) {
				t.Error("stored resource still references the source line")
			}
		}
	}
	if got := aggregator.resourceCounts["/short"]; got != 2 {
		t.Errorf("resource count = %d, want 2", got)
	}
}

func TestAggregatorReusesResponseSizeScratch(t *testing.T) {
	aggregator := NewAggregator()
	aggregator.Add(nginx.LogRecord{ResponseSize: ^uint64(0)})
	firstWord := &aggregator.responseSizeScratch.Bits()[0]
	aggregator.Add(nginx.LogRecord{ResponseSize: 1})

	if &aggregator.responseSizeScratch.Bits()[0] != firstWord {
		t.Error("Add() replaced the reusable response size buffer")
	}
	if got := aggregator.responseSizeSum.String(); got != "18446744073709551616" {
		t.Errorf("responseSizeSum = %s, want 18446744073709551616", got)
	}
}

func TestAggregatorResultLimitsResourcesToTopTen(t *testing.T) {
	aggregator := NewAggregator()
	resources := []string{
		"/l", "/k", "/j", "/i", "/h", "/g",
		"/f", "/e", "/d", "/c", "/b", "/a",
	}
	for _, resource := range resources {
		aggregator.Add(nginx.LogRecord{
			Status:   200,
			Resource: resource,
		})
	}
	for range 2 {
		aggregator.Add(nginx.LogRecord{
			Status:   200,
			Resource: "/l",
		})
	}

	want := []ResourceStats{
		{Resource: "/l", Count: 3},
		{Resource: "/a", Count: 1},
		{Resource: "/b", Count: 1},
		{Resource: "/c", Count: 1},
		{Resource: "/d", Count: 1},
		{Resource: "/e", Count: 1},
		{Resource: "/f", Count: 1},
		{Resource: "/g", Count: 1},
		{Resource: "/h", Count: 1},
		{Resource: "/i", Count: 1},
	}

	got := aggregator.Result().Resources
	if !slices.Equal(got, want) {
		t.Errorf("Result.Resources = %v, want %v", got, want)
	}
}
