package main

import (
	"context"
	"errors"
	"fmt"
	"incidentradar/internal/app"
	"incidentradar/internal/config"
	"incidentradar/internal/report"
	"incidentradar/internal/source"
	"io"
	"net/http"
)

const (
	exitSuccess       = 0
	exitInternalError = 1
	exitUsageError    = 2
)

func run(ctx context.Context, args []string, stdout, stderr io.Writer, client *http.Client) int {
	cfg, err := config.Parse(args)
	if err != nil {
		return reportError(stderr, err)
	}

	if cfg.Output != "" {
		if outputErr := report.ValidateOutput(cfg.Output); outputErr != nil {
			return reportError(stderr, outputErr)
		}
	}

	result, err := app.Run(ctx, cfg, client, stderr)
	if err != nil {
		return reportError(stderr, fmt.Errorf("analyze sources: %w", err))
	}

	reportData := report.NewData(result.Files, result.Statistics)
	renderer, err := report.NewRenderer(cfg.Format)
	if err != nil {
		return reportError(stderr, fmt.Errorf("create report renderer: %w", err))
	}

	body, err := renderer.Render(reportData)
	if err != nil {
		return reportError(stderr, fmt.Errorf("render report: %w", err))
	}

	if cfg.Output == "" {
		if err := report.Write(stdout, body); err != nil {
			return reportError(stderr, fmt.Errorf("write report to stdout: %w", err))
		}
	} else if err := report.WriteFile(cfg.Output, body); err != nil {
		return reportError(stderr, fmt.Errorf("save report: %w", err))
	}

	return exitSuccess
}

func reportError(stderr io.Writer, err error) int {
	exitCode := exitInternalError
	if errors.Is(err, config.ErrInvalidConfig) || errors.Is(err, source.ErrInvalidSource) || errors.Is(err, report.ErrInvalidOutput) {
		exitCode = exitUsageError
	}

	if _, writeErr := fmt.Fprintf(stderr, "ERROR: %v\n", err); writeErr != nil {
		return exitInternalError
	}

	return exitCode
}
