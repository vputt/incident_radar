package report

import (
	"errors"
	"incidentradar/internal/config"
	"strings"
	"testing"
)

func TestNewRenderer(t *testing.T) {
	tests := []struct {
		name         string
		format       config.Format
		wantFragment string
		wantErr      bool
	}{
		{
			name:         "json format",
			format:       config.FormatJSON,
			wantFragment: `"totalRequestsCount"`,
		},
		{
			name:         "default format",
			format:       config.DefaultFormat,
			wantFragment: `"totalRequestsCount"`,
		},
		{
			name:         "markdown format",
			format:       config.FormatMarkdown,
			wantFragment: "# Incident Radar",
		},
		{
			name:         "asciidoc format",
			format:       config.FormatASCIIDoc,
			wantFragment: "= Incident Radar",
		},
		{
			name:    "unsupported format",
			format:  config.Format("smth"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			renderer, err := NewRenderer(tt.format)
			if tt.wantErr {
				if !errors.Is(err, config.ErrInvalidConfig) {
					t.Fatalf("NewRenderer() error = %v, want %v", err, config.ErrInvalidConfig)
				}
				if renderer != nil {
					t.Errorf("NewRenderer() renderer = %T, want nil", renderer)
				}

				return
			}

			if err != nil {
				t.Fatalf("NewRenderer() error = %v", err)
			}

			result, err := renderer.Render(Data{})
			if err != nil {
				t.Fatalf("Renderer.Render() error = %v", err)
			}

			if !strings.Contains(string(result), tt.wantFragment) {
				t.Errorf("Renderer.Render() = %q, want fragment %q", result, tt.wantFragment)
			}
		})
	}
}
