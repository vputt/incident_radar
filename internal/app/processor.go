package app

import (
	"errors"
	"fmt"
	"incidentradar/internal/filter"
	"incidentradar/internal/nginx"
	"incidentradar/internal/stats"
	"io"
	"strings"
)

const malformedLineWarning = "WARN: skipped malformed log line"

// lineProcessor связывает парсинг строки, фильтрацию и накопление статистики
type lineProcessor struct {
	dateRange  filter.DateRange
	aggregator *stats.Aggregator
	warnings   io.Writer
}

// newLineProcessor создает обработчик строк с необходимыми зависимостями
func newLineProcessor(dateRange filter.DateRange, aggregator *stats.Aggregator, warnings io.Writer) *lineProcessor {
	return &lineProcessor{
		dateRange:  dateRange,
		aggregator: aggregator,
		warnings:   warnings,
	}
}

// Handle обрабатывает одну строку лога
func (p *lineProcessor) Handle(line string) error {
	if strings.TrimSpace(line) == "" {
		return nil
	}

	record, err := nginx.Parse(line)
	if errors.Is(err, nginx.ErrMalformedLine) {
		return p.HandleMalformed()
	}
	if err != nil {
		return fmt.Errorf("parse log line: %w", err)
	}

	if !p.dateRange.Contains(record.Timestamp) {
		return nil
	}

	p.aggregator.Add(record)

	return nil
}

// HandleMalformed записывает предупреждение о пропущенной строке
func (p *lineProcessor) HandleMalformed() error {
	if _, err := fmt.Fprintln(p.warnings, malformedLineWarning); err != nil {
		return fmt.Errorf("write malformed line warning: %w", err)
	}

	return nil
}
