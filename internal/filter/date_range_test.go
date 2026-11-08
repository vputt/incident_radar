package filter

import (
	"testing"
	"time"
)

func TestDateRangeContains(t *testing.T) {
	from := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, time.March, 3, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		from      *time.Time
		to        *time.Time
		timestamp time.Time
		want      bool
	}{
		{
			name:      "without boundaries",
			timestamp: time.Date(2025, time.April, 10, 12, 30, 0, 0, time.UTC),
			want:      true,
		},
		{
			name:      "only from accepts later date",
			from:      &from,
			timestamp: time.Date(2025, time.March, 2, 12, 30, 0, 0, time.UTC),
			want:      true,
		},
		{
			name:      "only from rejects earlier date",
			from:      &from,
			timestamp: time.Date(2025, time.February, 28, 23, 59, 0, 0, time.UTC),
			want:      false,
		},
		{
			name:      "only to accepts earlier date",
			to:        &to,
			timestamp: time.Date(2025, time.March, 2, 12, 30, 0, 0, time.UTC),
			want:      true,
		},
		{
			name:      "only to rejects later date",
			to:        &to,
			timestamp: time.Date(2025, time.March, 4, 0, 0, 0, 0, time.UTC),
			want:      false,
		},
		{
			name:      "both boundaries accept date inside range",
			from:      &from,
			to:        &to,
			timestamp: time.Date(2025, time.March, 2, 12, 30, 0, 0, time.UTC),
			want:      true,
		},
		{
			name:      "both boundaries reject date before range",
			from:      &from,
			to:        &to,
			timestamp: time.Date(2025, time.February, 28, 23, 59, 0, 0, time.UTC),
			want:      false,
		},
		{
			name:      "both boundaries reject date after range",
			from:      &from,
			to:        &to,
			timestamp: time.Date(2025, time.March, 4, 0, 0, 0, 0, time.UTC),
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dateRange := NewDateRange(tt.from, tt.to)

			if got := dateRange.Contains(tt.timestamp); got != tt.want {
				t.Errorf("DateRange.Contains() = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestDateRangeContainsBoundaries(t *testing.T) {
	from := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2025, time.March, 3, 0, 0, 0, 0, time.UTC)
	dateRange := NewDateRange(&from, &to)

	tests := []struct {
		name      string
		timestamp time.Time
	}{
		{
			name:      "from boundary",
			timestamp: time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			name:      "to boundary at end of day",
			timestamp: time.Date(2025, time.March, 3, 23, 59, 59, 0, time.UTC),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !dateRange.Contains(tt.timestamp) {
				t.Errorf("DateRange.Contains() = false, want true")
			}
		})
	}
}

func TestDateRangeContainsUsesRecordCalendarDate(t *testing.T) {
	to := time.Date(2025, time.March, 2, 0, 0, 0, 0, time.UTC)
	dateRange := NewDateRange(nil, &to)
	recordLocation := time.FixedZone("UTC-5", -5*60*60)
	timestamp := time.Date(2025, time.March, 2, 23, 30, 0, 0, recordLocation)

	if !dateRange.Contains(timestamp) {
		t.Errorf("DateRange.Contains() = false, want true")
	}
}

func TestNewDateRangeCopiesBoundaries(t *testing.T) {
	from := time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)
	dateRange := NewDateRange(&from, nil)

	from = time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC)
	timestamp := time.Date(2025, time.March, 2, 12, 0, 0, 0, time.UTC)

	if !dateRange.Contains(timestamp) {
		t.Errorf("DateRange.Contains() = false after source boundary change, want true")
	}
}
