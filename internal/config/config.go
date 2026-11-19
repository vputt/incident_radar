// Package config определяет и проверяет конфигурацию CLI Incident Radar
package config

import "time"

// Format определяет поддерживаемый формат отчета
type Format string

const (
	// FormatJSON выбирает отчет в формате JSON
	FormatJSON Format = "json"
	// FormatMarkdown выбирает отчет в формате Markdown
	FormatMarkdown Format = "markdown"
	// FormatASCIIDoc выбирает отчет в формате AsciiDoc
	FormatASCIIDoc Format = "asciidoc"
	// DefaultFormat используется, если флаг --format не указан
	DefaultFormat = FormatJSON
)

// Config содержит типизированные параметры командной строки
type Config struct {
	Path   string
	Format Format
	Output string
	From   *time.Time
	To     *time.Time
}
