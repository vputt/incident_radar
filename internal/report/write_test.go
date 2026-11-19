package report

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileCreatesNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	content := []byte("{\"totalRequestsCount\":1}\n")

	if err := WriteFile(path, content); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	// #nosec G304 -- путь создается тестом внутри t.TempDir
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	if !bytes.Equal(got, content) {
		t.Errorf("WriteFile() content = %q, want %q", got, content)
	}
}

func TestWriteFileCreatesEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")

	if err := WriteFile(path, nil); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat() error = %v", err)
	}

	if info.Size() != 0 {
		t.Errorf("WriteFile() file size = %d, want 0", info.Size())
	}
}

func TestWriteFileDoesNotOverwriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	original := []byte("original report")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	err := WriteFile(path, []byte("new report"))
	if !errors.Is(err, ErrInvalidOutput) {
		t.Errorf("WriteFile() error = %v, want %v", err, ErrInvalidOutput)
	}
	if !errors.Is(err, os.ErrExist) {
		t.Fatalf("WriteFile() error = %v, want %v", err, os.ErrExist)
	}

	// #nosec G304 -- путь создается тестом внутри t.TempDir
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}

	if !bytes.Equal(got, original) {
		t.Errorf("WriteFile() changed existing content to %q, want %q", got, original)
	}
}

func TestWriteFileOpenError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "report.json")

	err := WriteFile(path, []byte("report"))
	if !errors.Is(err, ErrInvalidOutput) {
		t.Errorf("WriteFile() error = %v, want %v", err, ErrInvalidOutput)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("WriteFile() error = %v, want %v", err, os.ErrNotExist)
	}
}

func TestWriteAndClose(t *testing.T) {
	content := []byte("report content")
	destination := &trackingWriteCloser{}

	if err := writeAndClose(destination, content); err != nil {
		t.Fatalf("writeAndClose() error = %v", err)
	}

	if !bytes.Equal(destination.Bytes(), content) {
		t.Errorf("writeAndClose() content = %q, want %q", destination.Bytes(), content)
	}

	if !destination.closed {
		t.Error("writeAndClose() did not close destination")
	}
}

func TestWriteAndCloseShortWrite(t *testing.T) {
	destination := &trackingWriteCloser{shortWrite: true}

	err := writeAndClose(destination, []byte("report"))
	if !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("writeAndClose() error = %v, want %v", err, io.ErrShortWrite)
	}

	if !destination.closed {
		t.Error("writeAndClose() did not close destination after short write")
	}
}

func TestWriteAndCloseErrors(t *testing.T) {
	writeErr := errors.New("write failed")
	closeErr := errors.New("close failed")

	tests := []struct {
		name      string
		writeErr  error
		closeErr  error
		wantWrite bool
		wantClose bool
	}{
		{
			name:      "write error",
			writeErr:  writeErr,
			wantWrite: true,
		},
		{
			name:      "close error",
			closeErr:  closeErr,
			wantClose: true,
		},
		{
			name:      "write and close errors",
			writeErr:  writeErr,
			closeErr:  closeErr,
			wantWrite: true,
			wantClose: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			destination := &trackingWriteCloser{
				writeErr: tt.writeErr,
				closeErr: tt.closeErr,
			}

			err := writeAndClose(destination, []byte("report"))
			if tt.wantWrite && !errors.Is(err, writeErr) {
				t.Errorf("writeAndClose() error = %v, want write error", err)
			}
			if tt.wantClose && !errors.Is(err, closeErr) {
				t.Errorf("writeAndClose() error = %v, want close error", err)
			}
			if !destination.closed {
				t.Error("writeAndClose() did not close destination")
			}
		})
	}
}

type trackingWriteCloser struct {
	bytes.Buffer
	writeErr   error
	closeErr   error
	shortWrite bool
	closed     bool
}

func (w *trackingWriteCloser) Write(content []byte) (int, error) {
	if w.writeErr != nil {
		return 0, w.writeErr
	}

	if w.shortWrite && len(content) > 0 {
		return w.Buffer.Write(content[:len(content)-1])
	}

	return w.Buffer.Write(content)
}

func (w *trackingWriteCloser) Close() error {
	w.closed = true

	return w.closeErr
}
