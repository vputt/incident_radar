package report

import (
	"bytes"
	"encoding/json"
	"incidentradar/internal/stats"
	"reflect"
	"testing"
)

func TestJSONRendererRender(t *testing.T) {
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

	renderer := jsonRenderer{}
	got, err := renderer.Render(data)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	const want = `{
		"files": ["file1.log", "file2.log"],
		"totalRequestsCount": 100,
		"responseSizeInBytes": {
			"average": 200.5,
			"max": 500,
			"p95": 400
		},
		"resources": [
			{"resource": "/api/v1/resource1", "count": 50},
			{"resource": "/api/v1/resource2", "count": 30}
		],
		"responseCodes": [
			{"code": 200, "count": 80},
			{"code": 404, "count": 20}
		],
		"protocols": ["HTTP/1.1", "HTTP/2.0"],
		"requestsByWeekday": [
			{"weekday": "Monday", "count": 10},
			{"weekday": "Tuesday", "count": 20},
			{"weekday": "Wednesday", "count": 30},
			{"weekday": "Thursday", "count": 40},
			{"weekday": "Friday", "count": 0},
			{"weekday": "Saturday", "count": 0},
			{"weekday": "Sunday", "count": 0}
		]
	}`

	assertJSONEqual(t, got, []byte(want))

	if len(got) == 0 || got[len(got)-1] != '\n' {
		t.Error("Render() result does not end with newline")
	}
}

func TestJSONRendererRenderEmptyData(t *testing.T) {
	data := NewData(nil, stats.Result{})
	renderer := jsonRenderer{}

	got, err := renderer.Render(data)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}

	const want = `{
		"files": [],
		"totalRequestsCount": 0,
		"responseSizeInBytes": {
			"average": 0,
			"max": 0,
			"p95": 0
		},
		"resources": [],
		"responseCodes": [],
		"protocols": [],
		"requestsByWeekday": [
			{"weekday": "Monday", "count": 0},
			{"weekday": "Tuesday", "count": 0},
			{"weekday": "Wednesday", "count": 0},
			{"weekday": "Thursday", "count": 0},
			{"weekday": "Friday", "count": 0},
			{"weekday": "Saturday", "count": 0},
			{"weekday": "Sunday", "count": 0}
		]
	}`

	assertJSONEqual(t, got, []byte(want))
}

func assertJSONEqual(t *testing.T, got, want []byte) {
	t.Helper()

	var gotValue any
	gotDecoder := json.NewDecoder(bytes.NewReader(got))
	gotDecoder.UseNumber()
	if err := gotDecoder.Decode(&gotValue); err != nil {
		t.Fatalf("json.Unmarshal() rendered report error = %v", err)
	}

	var wantValue any
	wantDecoder := json.NewDecoder(bytes.NewReader(want))
	wantDecoder.UseNumber()
	if err := wantDecoder.Decode(&wantValue); err != nil {
		t.Fatalf("json.Unmarshal() expected report error = %v", err)
	}

	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("Render() JSON = %s, want %s", got, want)
	}
}
