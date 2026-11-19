package report

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
)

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

func writeAndClose(destination io.WriteCloser, content []byte) error {
	_, writeErr := io.Copy(destination, bytes.NewReader(content))
	if writeErr != nil {
		writeErr = fmt.Errorf("write report: %w", writeErr)
	}

	closeErr := destination.Close()
	if closeErr != nil {
		closeErr = fmt.Errorf("close report: %w", closeErr)
	}

	return errors.Join(writeErr, closeErr)
}
