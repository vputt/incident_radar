package source

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveLocalFile(t *testing.T) {
	path := createTestFile(t, "access.log", "test log line\n")

	sources, err := Resolve(path, nil)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if len(sources) != 1 {
		t.Fatalf("Resolve() returned %d sources, want 1", len(sources))
	}

	if sources[0].Name() != path {
		t.Errorf("Source.Name() = %q, want %q", sources[0].Name(), path)
	}
}

func TestResolveGlob(t *testing.T) {
	directory := t.TempDir()
	paths := []string{
		filepath.Join(directory, "second.log"),
		filepath.Join(directory, "first.txt"),
	}

	for _, path := range paths {
		if err := os.WriteFile(path, []byte("test log line\n"), 0o600); err != nil {
			t.Fatalf("os.WriteFile(%q) error = %v", path, err)
		}
	}

	sources, err := Resolve(filepath.Join(directory, "*.*"), nil)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	wantNames := []string{
		filepath.Join(directory, "first.txt"),
		filepath.Join(directory, "second.log"),
	}

	if len(sources) != len(wantNames) {
		t.Fatalf("Resolve() returned %d sources, want %d", len(sources), len(wantNames))
	}

	for index, wantName := range wantNames {
		if sources[index].Name() != wantName {
			t.Errorf("Source[%d].Name() = %q, want %q", index, sources[index].Name(), wantName)
		}
	}
}

func TestResolveLocalErrors(t *testing.T) {
	directory := t.TempDir()
	unsupportedPath := filepath.Join(directory, "access.csv")
	if err := os.WriteFile(unsupportedPath, nil, 0o600); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v", unsupportedPath, err)
	}

	tests := []struct {
		name    string
		pattern string
	}{
		{
			name:    "no matches",
			pattern: filepath.Join(directory, "*.log"),
		},
		{
			name:    "invalid pattern",
			pattern: "[",
		},
		{
			name:    "unsupported extension",
			pattern: unsupportedPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Resolve(tt.pattern, nil)
			if !errors.Is(err, ErrInvalidSource) {
				t.Errorf("Resolve() error = %v, want ErrInvalidSource", err)
			}
		})
	}
}

func TestResolveHTTP(t *testing.T) {
	tests := []struct {
		name   string
		rawURL string
	}{
		{name: "lowercase scheme", rawURL: "https://example.com/access.txt"},
		{name: "uppercase scheme", rawURL: "HTTP://example.com/access.txt"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources, err := Resolve(tt.rawURL, &http.Client{})
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}

			if len(sources) != 1 {
				t.Fatalf("Resolve() returned %d sources, want 1", len(sources))
			}

			if sources[0].Name() != tt.rawURL {
				t.Errorf("Source.Name() = %q, want %q", sources[0].Name(), tt.rawURL)
			}
		})
	}
}

func TestResolveMalformedHTTPURL(t *testing.T) {
	const rawURL = "http://example.com/%"

	_, err := Resolve(rawURL, &http.Client{})
	if !errors.Is(err, ErrInvalidSource) {
		t.Fatalf("Resolve() error = %v, want ErrInvalidSource", err)
	}

	if !strings.Contains(err.Error(), "invalid URL") {
		t.Errorf("Resolve() error = %q, want invalid URL message", err)
	}
}
