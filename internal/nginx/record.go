// Package nginx разбирает строки access-логов NGINX
package nginx

import "time"

// LogRecord содержит данные одной корректно разобранной строки лога
type LogRecord struct {
	IP           string
	Timestamp    time.Time
	Method       string
	Resource     string
	Protocol     string
	Status       int
	ResponseSize uint64
}
