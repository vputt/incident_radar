package report

import (
	"fmt"
	"incidentradar/internal/config"
)

// Renderer преобразует общую модель отчета в выбранный формат
type Renderer interface {
	Render(Data) ([]byte, error)
}

// NewRenderer создает рендерер для выбранного формата отчета
func NewRenderer(format config.Format) (Renderer, error) {
	switch format {
	case config.FormatJSON:
		return jsonRenderer{}, nil
	case config.FormatMarkdown:
		return markdownRenderer{}, nil
	case config.FormatASCIIDoc:
		return asciidocRenderer{}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported report format %q", config.ErrInvalidConfig, format)
	}
}
