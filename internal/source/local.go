package source

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type localSource struct {
	path string
}

func newLocalSource(path string) (localSource, error) {
	if err := validateLocalPath(path); err != nil {
		return localSource{}, err
	}
	return localSource{path: path}, nil
}

func (ls localSource) Name() string {
	return ls.path
}

func (ls localSource) Open(_ context.Context) (io.ReadCloser, error) {
	file, err := os.Open(ls.path)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot open local file %q: %w", ErrInvalidSource, ls.path, err)
	}

	info, err := file.Stat()
	if err != nil {
		statErr := fmt.Errorf("%w: cannot stat local file %q: %w", ErrInvalidSource, ls.path, err)
		return nil, errors.Join(statErr, file.Close())
	}

	if !info.Mode().IsRegular() {
		typeErr := fmt.Errorf("%w: local path %q is not a regular file", ErrInvalidSource, ls.path)
		return nil, errors.Join(typeErr, file.Close())
	}
	return file, nil
}

func validateLocalPath(path string) error {
	if path == "" {
		return fmt.Errorf("%w: local file path is empty", ErrInvalidSource)
	}

	switch filepath.Ext(path) {
	case ".log", ".txt":
		return nil
	default:
		return fmt.Errorf("%w: local file path must have .log or .txt extension, got %q", ErrInvalidSource, filepath.Ext(path))
	}
}
