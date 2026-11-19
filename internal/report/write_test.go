package report

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestWrite(t *testing.T) {
	content := []byte("report content")
	var destination bytes.Buffer

	if err := Write(&destination, content); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if !bytes.Equal(destination.Bytes(), content) {
		t.Errorf("Write() content = %q, want %q", destination.Bytes(), content)
	}
}

func TestWriteErrors(t *testing.T) {
	writeErr := errors.New("write failed")
	tests := []struct {
		name        string
		destination io.Writer
		wantErr     error
	}{
		{name: "write error", destination: failingReportWriter{err: writeErr}, wantErr: writeErr},
		{name: "short write", destination: failingReportWriter{shortWrite: true}, wantErr: io.ErrShortWrite},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Write(tt.destination, []byte("report"))
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Write() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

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

func TestValidateOutput(t *testing.T) {
	directory := t.TempDir()
	existing := filepath.Join(directory, "existing.json")
	if err := os.WriteFile(existing, []byte("original"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	tests := []struct {
		name      string
		path      string
		wantCause error
		wantErr   bool
	}{
		{name: "new file", path: filepath.Join(directory, "new.json")},
		{name: "empty path", wantErr: true},
		{name: "existing file", path: existing, wantCause: os.ErrExist, wantErr: true},
		{name: "existing directory", path: directory, wantCause: os.ErrExist, wantErr: true},
		{name: "missing parent", path: filepath.Join(directory, "missing", "report.json"), wantCause: os.ErrNotExist, wantErr: true},
		{name: "parent is a file", path: filepath.Join(existing, "report.json"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOutput(tt.path)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidOutput) {
					t.Fatalf("ValidateOutput() error = %v, want %v", err, ErrInvalidOutput)
				}
				if tt.wantCause != nil && !errors.Is(err, tt.wantCause) {
					t.Errorf("ValidateOutput() error = %v, want cause %v", err, tt.wantCause)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateOutput() error = %v", err)
			}
			if _, err := os.Lstat(tt.path); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("ValidateOutput() created a file: Lstat error = %v", err)
			}
		})
	}
}

func TestValidateOutputRejectsDanglingSymlink(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "report.json")
	if err := os.Symlink(filepath.Join(directory, "missing.json"), path); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlink creation is unavailable: %v", err)
		}
		t.Fatalf("os.Symlink() error = %v", err)
	}
	if err := ValidateOutput(path); !errors.Is(err, ErrInvalidOutput) || !errors.Is(err, os.ErrExist) {
		t.Errorf("ValidateOutput() error = %v, want existing output", err)
	}
}

func TestWriteFileRejectsOutputCreatedAfterValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	if err := ValidateOutput(path); err != nil {
		t.Fatalf("ValidateOutput() error = %v", err)
	}
	if err := os.WriteFile(path, []byte("created later"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	if err := WriteFile(path, []byte("new report")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("WriteFile() error = %v, want %v", err, os.ErrExist)
	}
	// #nosec G304 -- путь создается тестом внутри t.TempDir
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(got) != "created later" {
		t.Errorf("WriteFile() changed output to %q", got)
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

type failingReportWriter struct {
	err        error
	shortWrite bool
}

func (w failingReportWriter) Write(content []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	if w.shortWrite && len(content) > 0 {
		return len(content) - 1, nil
	}

	return len(content), nil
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
