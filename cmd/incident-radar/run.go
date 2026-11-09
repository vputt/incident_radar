package main

import (
	"context"
	"errors"
	"fmt"
	"incidentradar/internal/app"
	"incidentradar/internal/config"
	"incidentradar/internal/source"
	"io"
	"net/http"
)

const (
	exitSuccess       = 0
	exitInternalError = 1
	exitUsageError    = 2
)

func run(ctx context.Context, args []string, _, stderr io.Writer, client *http.Client) int {
	cfg, err := config.Parse(args)
	if err != nil {
		return reportError(stderr, err)
	}

	if _, err := app.Run(ctx, cfg, client, stderr); err != nil {
		return reportError(stderr, err)
	}

	return exitSuccess
}

func reportError(stderr io.Writer, err error) int {
	exitCode := exitInternalError
	if errors.Is(err, config.ErrInvalidConfig) || errors.Is(err, source.ErrInvalidSource) {
		exitCode = exitUsageError
	}

	if _, writeErr := fmt.Fprintf(stderr, "ERROR: %v\n", err); writeErr != nil {
		return exitInternalError
	}

	return exitCode
}
