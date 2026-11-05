package config

import "errors"

// ErrInvalidConfig обозначает ошибки разбора и проверки параметров командной строки
var ErrInvalidConfig = errors.New("invalid configuration")
