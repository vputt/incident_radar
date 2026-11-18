// Package stream предоставляет потоковую обработку входных данных
package stream

import (
	"bufio"
	"errors"
	"fmt"
	"io"
)

const (
	initialBufferSize = 64 * 1024
	maxLineSize       = 1024 * 1024
)

// LineHandler обрабатывает одну прочитанную строку
type LineHandler func(line string) error

// MalformedLineHandler обрабатывает пропуск слишком длинной строки
type MalformedLineHandler func() error

// ForEachLine последовательно передает строки из reader в handle
func ForEachLine(reader io.Reader, handle LineHandler, handleMalformed MalformedLineHandler) error {
	buffered := bufio.NewReaderSize(reader, initialBufferSize)
	line := make([]byte, 0, initialBufferSize)
	oversized := false

	for {
		fragment, readErr := buffered.ReadSlice('\n')
		hasLineEnd := len(fragment) > 0 && fragment[len(fragment)-1] == '\n'
		if hasLineEnd {
			fragment = fragment[:len(fragment)-1]
		}

		if !oversized {
			if len(fragment) > maxLineSize-len(line) {
				oversized = true
				line = nil
			} else {
				line = append(line, fragment...)
			}
		}

		if hasLineEnd || errors.Is(readErr, io.EOF) {
			if oversized {
				if err := handleMalformed(); err != nil {
					return fmt.Errorf("handle malformed log line: %w", err)
				}
			} else if len(fragment) > 0 || len(line) > 0 || hasLineEnd {
				if len(line) > 0 && line[len(line)-1] == '\r' {
					line = line[:len(line)-1]
				}
				if err := handle(string(line)); err != nil {
					return fmt.Errorf("handle log line: %w", err)
				}
			}

			line = line[:0]
			oversized = false
		}

		switch {
		case readErr == nil, errors.Is(readErr, bufio.ErrBufferFull):
			continue
		case errors.Is(readErr, io.EOF):
			return nil
		default:
			return fmt.Errorf("%w: read log lines: %w", ErrRead, readErr)
		}
	}
}
