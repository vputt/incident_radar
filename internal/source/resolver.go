package source

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
)

// Resolve преобразует путь в непустой список источников
func Resolve(path string, client *http.Client) ([]Source, error) {
	if hasHTTPScheme(path) {
		return resolveHTTP(path, client)
	}

	return resolveLocalPath(path)
}

func resolveLocalPath(pattern string) ([]Source, error) {
	paths, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid glob pattern %q: %w", ErrInvalidSource, pattern, err)
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("%w: glob pattern %q matched no files", ErrInvalidSource, pattern)
	}

	sources := make([]Source, 0, len(paths))

	for _, path := range paths {
		local, err := newLocalSource(path)
		if err != nil {
			return nil, err
		}
		sources = append(sources, local)
	}
	// filepath.Glob возвращает совпадения в лексикографическом порядке
	return sources, nil
}

func hasHTTPScheme(path string) bool {
	parsedURL, err := url.Parse(path)
	if err != nil {
		return false
	}

	switch parsedURL.Scheme {
	case "http", "https":
		return true
	default:
		return false
	}
}

func resolveHTTP(path string, client *http.Client) ([]Source, error) {
	remote, err := newHTTPSource(path, client)
	if err != nil {
		return nil, err
	}

	return []Source{remote}, nil
}
