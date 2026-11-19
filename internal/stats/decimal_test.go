package stats

import (
	"encoding/json"
	"math/big"
	"testing"
)

func TestDecimalFormatting(t *testing.T) {
	tests := []struct {
		name       string
		whole      uint64
		hundredths uint8
		want       string
		wantFixed  string
	}{
		{name: "zero", want: "0", wantFixed: "0.00"},
		{name: "whole", whole: 500, want: "500", wantFixed: "500.00"},
		{name: "one hundredth", whole: 1, hundredths: 2, want: "1.02", wantFixed: "1.02"},
		{name: "trailing zero", whole: 200, hundredths: 50, want: "200.5", wantFixed: "200.50"},
		{name: "large fraction", whole: 140737488355328, hundredths: 33, want: "140737488355328.33", wantFixed: "140737488355328.33"},
		{name: "maximum whole", whole: ^uint64(0), want: "18446744073709551615", wantFixed: "18446744073709551615.00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := NewDecimal(tt.whole, tt.hundredths)
			if err != nil {
				t.Fatalf("NewDecimal() error = %v", err)
			}
			if got := value.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
			if got := value.FixedString(); got != tt.wantFixed {
				t.Errorf("FixedString() = %q, want %q", got, tt.wantFixed)
			}
			body, err := json.Marshal(value)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if string(body) != tt.want {
				t.Errorf("JSON = %s, want unquoted number %s", body, tt.want)
			}
		})
	}
}

func TestNewDecimalRejectsInvalidHundredths(t *testing.T) {
	if _, err := NewDecimal(1, 100); err == nil {
		t.Error("NewDecimal() accepted hundredths outside 0..99")
	}
}

func TestAverageResponseSizeRounding(t *testing.T) {
	tests := []struct {
		sum   int64
		count uint64
		want  string
	}{
		{sum: 0, count: 0, want: "0"},
		{sum: 0, count: 2, want: "0"},
		{sum: 1, count: 3, want: "0.33"},
		{sum: 2, count: 3, want: "0.67"},
		{sum: 203, count: 200, want: "1.02"},
		{sum: 1999, count: 2000, want: "1"},
	}
	for _, tt := range tests {
		got := averageResponseSize(big.NewInt(tt.sum), tt.count)
		if got.String() != tt.want {
			t.Errorf("averageResponseSize(%d, %d) = %s, want %s", tt.sum, tt.count, got, tt.want)
		}
	}
}
