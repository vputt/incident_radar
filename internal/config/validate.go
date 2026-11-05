package config

import (
	"fmt"
	"path/filepath"
)

// Validate проверяет правила конфигурации, не требующие доступа к файловой системе или сети
func (c Config) Validate() error {
	if c.Path == "" {
		return fmt.Errorf("%w: --path is required", ErrInvalidConfig)
	}

	if c.Output == "" {
		return fmt.Errorf("%w: --output is required", ErrInvalidConfig)
	}

	expectedExtension, err := expectedOutputExtension(c.Format)
	if err != nil {
		return err
	}

	if c.From != nil && c.To != nil && !c.From.Before(*c.To) {
		return fmt.Errorf("%w: --from date must be earlier than --to date", ErrInvalidConfig)
	}

	actualExtension := filepath.Ext(c.Output)
	if actualExtension != expectedExtension {
		return fmt.Errorf(
			"%w: output extension for format %q must be %q",
			ErrInvalidConfig,
			c.Format,
			expectedExtension,
		)
	}
	return nil
}

func expectedOutputExtension(format Format) (string, error) {
	switch format {
	case FormatJSON:
		return ".json", nil
	case FormatMarkdown:
		return ".md", nil
	default:
		return "", fmt.Errorf("%w: unsupported --format %q", ErrInvalidConfig, format)
	}
}
