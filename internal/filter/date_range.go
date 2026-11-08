// Package filter отбирает записи лога по заданным условиям
package filter

import (
	"time"
)

// DateRange определяет необязательные границы календарных дат
type DateRange struct {
	from    time.Time
	to      time.Time
	hasFrom bool
	hasTo   bool
}

// NewDateRange создает независимый диапазон из необязательных границ
func NewDateRange(from, to *time.Time) DateRange {
	var dateRange DateRange

	if from != nil {
		dateRange.from = calendarDate(*from)
		dateRange.hasFrom = true
	}

	if to != nil {
		dateRange.to = calendarDate(*to)
		dateRange.hasTo = true
	}

	return dateRange
}

// Contains проверяет вхождение календарной даты в диапазон включительно
func (r DateRange) Contains(timestamp time.Time) bool {
	date := calendarDate(timestamp)
	if r.hasFrom && date.Before(r.from) {
		return false
	}
	if r.hasTo && date.After(r.to) {
		return false
	}

	return true
}

func calendarDate(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
