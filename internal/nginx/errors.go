package nginx

import "errors"

// ErrMalformedLine обозначает некорректный формат строки лога
var ErrMalformedLine = errors.New("malformed log line")
