// Package stream предоставляет потоковую обработку входных данных
package stream

import (
	"bufio"
	"fmt"
	"io"
)

// LineHandler обрабатывает одну прочитанную строку
type LineHandler func(line string) error

// ForEachLine последовательно передает строки из reader в handle
func ForEachLine(reader io.Reader, handle LineHandler) error {
	scanner := bufio.NewScanner(reader)

	const (
		initialBufferSize = 64 * 1024
		maxLineSize       = 1024 * 1024
	)

	scanner.Buffer(
		make([]byte, initialBufferSize),
		maxLineSize,
	)

	for scanner.Scan() {
		if err := handle(scanner.Text()); err != nil {
			return fmt.Errorf("handle log line: %w", err)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("read log lines: %w", err)
	}

	return nil
}
