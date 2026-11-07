package source

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

var _ Source = localSource{}

func TestLocalSourceOpen(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
	}{
		{
			name:     "log file",
			fileName: "access.log",
		},
		{
			name:     "txt file",
			fileName: "access.txt",
		},
	}

	const content = "test log line\n"

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := createTestFile(t, tt.fileName, content)

			logSource, err := newLocalSource(path)
			if err != nil {
				t.Fatalf("newLocalSource() error = %v", err)
			}

			reader, err := logSource.Open(context.Background())
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}

			t.Cleanup(func() {
				if closeErr := reader.Close(); closeErr != nil {
					t.Errorf("Close() error = %v", closeErr)
				}
			})

			got, err := io.ReadAll(reader)
			if err != nil {
				t.Fatalf("io.ReadAll() error = %v", err)
			}

			if string(got) != content {
				t.Errorf("content = %q, want %q", string(got), content)
			}
		})
	}
}

func TestLocalSourceName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")

	logSource, err := newLocalSource(path)
	if err != nil {
		t.Fatalf("newLocalSource() error = %v", err)
	}

	if logSource.Name() != path {
		t.Errorf("Name() = %q, want %q", logSource.Name(), path)
	}
}

func TestNewLocalSourceInvalidPath(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{
			name: "empty path",
			path: "",
		},
		{
			name: "unsupported extension",
			path: "access.csv",
		},
		{
			name: "missing extension",
			path: "access",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newLocalSource(tt.path)
			if !errors.Is(err, ErrInvalidSource) {
				t.Errorf("newLocalSource() error = %v, want ErrInvalidSource", err)
			}
		})
	}
}

func TestLocalSourceOpenErrors(t *testing.T) {
	tests := []struct {
		name       string
		createPath func(t *testing.T) string
		wantCause  error
	}{
		{
			name: "missing file",
			createPath: func(t *testing.T) string {
				t.Helper()

				return filepath.Join(t.TempDir(), "missing.log")
			},
			wantCause: os.ErrNotExist,
		},
		{
			name: "directory instead of file",
			createPath: func(t *testing.T) string {
				t.Helper()

				path := filepath.Join(t.TempDir(), "logs.txt")
				if err := os.Mkdir(path, 0o700); err != nil {
					t.Fatalf("os.Mkdir(%q) error = %v", path, err)
				}

				return path
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.createPath(t)

			logSource, err := newLocalSource(path)
			if err != nil {
				t.Fatalf("newLocalSource() error = %v", err)
			}

			reader, err := logSource.Open(context.Background())
			if reader != nil {
				if closeErr := reader.Close(); closeErr != nil {
					t.Errorf("Close() error = %v", closeErr)
				}

				t.Error("Open() returned a reader, want nil")
			}

			if !errors.Is(err, ErrInvalidSource) {
				t.Errorf("Open() error = %v, want ErrInvalidSource", err)
			}

			if tt.wantCause != nil && !errors.Is(err, tt.wantCause) {
				t.Errorf("Open() error = %v, want cause %v", err, tt.wantCause)
			}
		})
	}
}

func createTestFile(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v", path, err)
	}

	return path
}
