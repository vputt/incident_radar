package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    Config
		wantErr error
	}{
		{
			name: "default format",
			args: []string{
				"--path", "/logs/access.log",
				"--output", "/tmp/report.json",
			},
			want: Config{
				Path:   "/logs/access.log",
				Format: DefaultFormat,
				Output: "/tmp/report.json",
			},
		},
		{
			name: "default format with stdout",
			args: []string{
				"--path", "/logs/access.log",
			},
			want: Config{
				Path:   "/logs/access.log",
				Format: DefaultFormat,
			},
		},
		{
			name: "custom long flags",
			args: []string{
				"--path", "/logs/access.log",
				"--format", "markdown",
				"--output", "/tmp/report.md",
				"--from", "2025-03-01",
				"--to", "2025-03-05",
			},
			want: Config{
				Path:   "/logs/access.log",
				Format: FormatMarkdown,
				Output: "/tmp/report.md",
				From:   datePointer(t, "2025-03-01"),
				To:     datePointer(t, "2025-03-05"),
			},
		},
		{
			name: "custom short flags",
			args: []string{
				"-p", "/logs/access.log",
				"-f", "markdown",
				"-o", "/tmp/report.md",
			},
			want: Config{
				Path:   "/logs/access.log",
				Format: FormatMarkdown,
				Output: "/tmp/report.md",
			},
		},
		{
			name: "asciidoc format",
			args: []string{
				"--path", "/logs/access.log",
				"--format", "asciidoc",
				"--output", "/tmp/report.adoc",
			},
			want: Config{
				Path:   "/logs/access.log",
				Format: FormatASCIIDoc,
				Output: "/tmp/report.adoc",
			},
		},
		{
			name: "unknown flag",
			args: []string{
				"--path", "/logs/access.log",
				"--output", "/tmp/report.json",
				"--unknown", "value",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "missing flag value",
			args: []string{
				"--path",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "invalid from date format",
			args: []string{
				"--path", "/logs/access.log",
				"--output", "/tmp/report.json",
				"--from", "01-03-2025",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "validation error",
			args: []string{
				"--path", "/logs/access.log",
				"--format", "xml",
				"--output", "/tmp/report.xml",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "unexpected positional argument",
			args: []string{
				"--path", "/logs/access.log",
				"--output", "/tmp/report.json",
				"unexpected",
			},
			wantErr: ErrInvalidConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.args)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Parse() error = %v, want %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Parse() unexpected error = %v", err)
			}

			assertConfigEqual(t, got, tt.want)
		})
	}
}

func TestValidate(t *testing.T) {
	from := datePointer(t, "2025-03-01")
	to := datePointer(t, "2025-03-05")
	earlier := datePointer(t, "2025-02-28")

	tests := []struct {
		name    string
		config  Config
		wantErr error
	}{
		{
			name: "valid json config",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
			},
		},
		{
			name: "valid markdown config",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatMarkdown,
				Output: "/tmp/report.md",
			},
		},
		{
			name: "valid from only",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
				From:   from,
			},
		},
		{
			name: "valid to only",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
				To:     to,
			},
		},
		{
			name: "valid date range",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
				From:   from,
				To:     to,
			},
		},
		{
			name:    "empty config",
			config:  Config{},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "missing path",
			config: Config{
				Format: FormatJSON,
				Output: "/tmp/report.json",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "valid json stdout",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
			},
		},
		{
			name: "valid markdown stdout",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatMarkdown,
			},
		},
		{
			name: "valid asciidoc stdout",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatASCIIDoc,
			},
		},
		{
			name: "unsupported format",
			config: Config{
				Path:   "/logs/access.log",
				Format: Format("xml"),
				Output: "/tmp/report.xml",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "unsupported format with stdout",
			config: Config{
				Path:   "/logs/access.log",
				Format: Format("xml"),
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "equal dates",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
				From:   from,
				To:     datePointer(t, "2025-03-01"),
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "from after to",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.json",
				From:   from,
				To:     earlier,
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "json with markdown extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.md",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "markdown with json extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatMarkdown,
				Output: "/tmp/report.json",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "asciidoc with markdown extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatASCIIDoc,
				Output: "/tmp/report.md",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "json with asciidoc extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.adoc",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "unsupported output extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report.txt",
			},
			wantErr: ErrInvalidConfig,
		},
		{
			name: "output without extension",
			config: Config{
				Path:   "/logs/access.log",
				Format: FormatJSON,
				Output: "/tmp/report",
			},
			wantErr: ErrInvalidConfig,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestParseRejectsExplicitEmptyDates(t *testing.T) {
	for _, name := range []string{"from", "to"} {
		for _, suffix := range [][]string{{"--" + name, ""}, {"--" + name + "="}} {
			t.Run(strings.Join(suffix, " "), func(t *testing.T) {
				args := []string{"--path", "access.log", "--output", "report.json"}
				_, err := Parse(append(args, suffix...))
				if !errors.Is(err, ErrInvalidConfig) {
					t.Fatalf("Parse() error = %v, want %v", err, ErrInvalidConfig)
				}
				if !strings.Contains(err.Error(), "--"+name) {
					t.Errorf("Parse() error = %v, want flag name %q", err, name)
				}
			})
		}
	}
}

func assertConfigEqual(t *testing.T, got, want Config) {
	t.Helper()

	if got.Path != want.Path {
		t.Errorf("Config.Path = %q, want %q", got.Path, want.Path)
	}

	if got.Format != want.Format {
		t.Errorf("Config.Format = %q, want %q", got.Format, want.Format)
	}

	if got.Output != want.Output {
		t.Errorf("Config.Output = %q, want %q", got.Output, want.Output)
	}

	assertTimeEqual(t, "Config.From", got.From, want.From)
	assertTimeEqual(t, "Config.To", got.To, want.To)
}

func assertTimeEqual(t *testing.T, field string, got, want *time.Time) {
	t.Helper()

	if got == nil || want == nil {
		if got != want {
			t.Errorf("%s = %v, want %v", field, got, want)
		}

		return
	}

	if !got.Equal(*want) {
		t.Errorf("%s = %v, want %v", field, got, want)
	}
}

func datePointer(t *testing.T, value string) *time.Time {
	t.Helper()

	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatalf("failed to prepare test date %q: %v", value, err)
	}

	return &date
}
