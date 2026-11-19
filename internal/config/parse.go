package config

import (
	"flag"
	"fmt"
	"time"
)

// Parse преобразует аргументы командной строки в типизированный Config
func Parse(args []string) (Config, error) {
	var values flagValues
	flagSet := newFlagSet(&values)

	if err := flagSet.Parse(args); err != nil {
		return Config{}, fmt.Errorf("%w: parse flags: %w", ErrInvalidConfig, err)
	}

	if flagSet.NArg() != 0 {
		return Config{}, fmt.Errorf("%w: unexpected positional arguments %v", ErrInvalidConfig, flagSet.Args())
	}

	var emptyDate string
	flagSet.Visit(func(f *flag.Flag) {
		if (f.Name == "from" || f.Name == "to") && f.Value.String() == "" {
			emptyDate = f.Name
		}
	})
	if emptyDate != "" {
		return Config{}, fmt.Errorf("%w: --%s date must not be empty", ErrInvalidConfig, emptyDate)
	}

	return values.buildConfig()
}

func (values flagValues) buildConfig() (Config, error) {
	from, err := parseOptionalDate("from", values.from)
	if err != nil {
		return Config{}, err
	}

	to, err := parseOptionalDate("to", values.to)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Path:   values.path,
		Format: Format(values.format),
		Output: values.output,
		From:   from,
		To:     to,
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseOptionalDate(name, value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid date for --%s %q: %w", ErrInvalidConfig, name, value, err)
	}

	return &parsed, nil
}
