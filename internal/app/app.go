// Package app связывает конфигурацию, источники и потоковую обработку
package app

import (
	"context"
	"errors"
	"fmt"
	"incidentradar/internal/config"
	"incidentradar/internal/filter"
	"incidentradar/internal/source"
	"incidentradar/internal/stats"
	"incidentradar/internal/stream"
	"io"
	"net/http"
)

// Result содержит результат обработки источников
type Result struct {
	Files      []string
	Statistics stats.Result
}

// Run обрабатывает все источники из конфигурации
func Run(ctx context.Context, c config.Config, client *http.Client, warnings io.Writer) (Result, error) {
	sources, err := source.Resolve(c.Path, client)
	if err != nil {
		return Result{}, fmt.Errorf("resolve source %q: %w", c.Path, err)
	}

	dateRange := filter.NewDateRange(c.From, c.To)
	aggregator := stats.NewAggregator()
	processor := newLineProcessor(dateRange, aggregator, warnings)

	if err := processSources(ctx, sources, processor.Handle, processor.HandleMalformed); err != nil {
		return Result{}, err
	}

	files := make([]string, 0, len(sources))
	for _, src := range sources {
		files = append(files, src.Name())
	}

	return Result{
		Files:      files,
		Statistics: aggregator.Result(),
	}, nil
}

func processSources(ctx context.Context, s []source.Source, handle stream.LineHandler, handleMalformed stream.MalformedLineHandler) error {
	for _, src := range s {
		if err := processSource(ctx, src, handle, handleMalformed); err != nil {
			return fmt.Errorf("process source %q: %w", src.Name(), err)
		}
	}
	return nil
}

func processSource(ctx context.Context, s source.Source, handle stream.LineHandler, handleMalformed stream.MalformedLineHandler) error {
	reader, err := s.Open(ctx)
	if err != nil {
		return fmt.Errorf("open source: %w", err)
	}
	processErr := stream.ForEachLine(reader, handle, handleMalformed)
	if errors.Is(processErr, stream.ErrRead) {
		processErr = fmt.Errorf("%w: read source: %w", source.ErrInvalidSource, processErr)
	}

	closeErr := reader.Close()
	if closeErr != nil {
		closeErr = fmt.Errorf("close source: %w", closeErr)
	}

	return errors.Join(processErr, closeErr)
}
