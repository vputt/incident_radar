package report

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ValidateOutput проверяет путь до чтения источников
func ValidateOutput(path string) error {
	if path == "" {
		return fmt.Errorf("%w: output path is empty", ErrInvalidOutput)
	}

	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%w: output path %q already exists: %w", ErrInvalidOutput, path, os.ErrExist)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: check output path %q: %w", ErrInvalidOutput, path, err)
	}

	parent := filepath.Dir(path)
	info, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("%w: check output directory %q: %w", ErrInvalidOutput, parent, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: output parent %q is not a directory", ErrInvalidOutput, parent)
	}

	return nil
}

// WriteFile сохраняет готовый отчет в новый файл без перезаписи существующего
func WriteFile(path string, content []byte) error {
	// #nosec G304 -- путь явно передается пользователем локальной CLI-утилиты
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("%w: create report file %q: %w", ErrInvalidOutput, path, err)
	}

	if err := writeAndClose(file, content); err != nil {
		removeErr := os.Remove(path)
		if removeErr != nil {
			removeErr = fmt.Errorf("remove incomplete report file %q: %w", path, removeErr)
		}

		return errors.Join(fmt.Errorf("save report file %q: %w", path, err), removeErr)
	}

	return nil
}

// Write записывает готовый отчет в переданное назначение
func Write(destination io.Writer, content []byte) error {
	_, err := io.Copy(destination, bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("write report: %w", err)
	}

	return nil
}

func writeAndClose(destination io.WriteCloser, content []byte) error {
	writeErr := Write(destination, content)

	closeErr := destination.Close()
	if closeErr != nil {
		closeErr = fmt.Errorf("close report: %w", closeErr)
	}

	return errors.Join(writeErr, closeErr)
}
