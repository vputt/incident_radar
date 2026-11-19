// Package report содержит модель и форматы итогового отчета
package report

import (
	"incidentradar/internal/stats"
)

// Data содержит данные итогового отчета
type Data struct {
	Files               []string           `json:"files"`
	TotalRequestsCount  uint64             `json:"totalRequestsCount"`
	ResponseSizeInBytes ResponseSize       `json:"responseSizeInBytes"`
	Resources           []Resource         `json:"resources"`
	ResponseCodes       []ResponseCode     `json:"responseCodes"`
	Protocols           []string           `json:"protocols"`
	RequestsByWeekday   [7]WeekdayRequests `json:"requestsByWeekday"`
}

// ResponseSize содержит статистику размеров ответов
type ResponseSize struct {
	Average stats.Decimal `json:"average"`
	Max     uint64        `json:"max"`
	P95     stats.Decimal `json:"p95"`
}

// Resource содержит статистику обращений к ресурсу
type Resource struct {
	Resource string `json:"resource"`
	Count    uint64 `json:"count"`
}

// ResponseCode содержит статистику HTTP-кода
type ResponseCode struct {
	Code  int    `json:"code"`
	Count uint64 `json:"count"`
}

// WeekdayRequests содержит число запросов за день недели
type WeekdayRequests struct {
	Weekday string `json:"weekday"`
	Count   uint64 `json:"count"`
}

// NewData создает модель отчета из списка источников и готовой статистики
func NewData(files []string, stat stats.Result) Data {
	filesCopy := make([]string, len(files))
	copy(filesCopy, files)

	resourcesCopy := make([]Resource, len(stat.Resources))
	for i, r := range stat.Resources {
		resourcesCopy[i] = Resource{
			Resource: r.Resource,
			Count:    r.Count,
		}
	}

	responseCodesCopy := make([]ResponseCode, len(stat.ResponseCodes))
	for i, rc := range stat.ResponseCodes {
		responseCodesCopy[i] = ResponseCode{
			Code:  rc.Code,
			Count: rc.Count,
		}
	}

	protocolsCopy := make([]string, len(stat.Protocols))
	copy(protocolsCopy, stat.Protocols)

	var requestsByWeekday [7]WeekdayRequests
	for i, weekday := range stat.RequestsByWeekday {
		if weekday.Weekday == "" {
			weekday.Weekday = [...]string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}[i]
		}
		requestsByWeekday[i] = WeekdayRequests{Weekday: weekday.Weekday, Count: weekday.Count}
	}

	return Data{
		Files:              filesCopy,
		TotalRequestsCount: stat.TotalRequests,
		ResponseSizeInBytes: ResponseSize{
			Average: stat.ResponseSize.Average,
			Max:     stat.ResponseSize.Max,
			P95:     stat.ResponseSize.P95,
		},
		Resources:         resourcesCopy,
		ResponseCodes:     responseCodesCopy,
		Protocols:         protocolsCopy,
		RequestsByWeekday: requestsByWeekday,
	}
}
