package config

import (
	"strings"
	"testing"
)

func TestUnmarshallYAMLContent_Validation(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantErr     bool
		errContains string
	}{
		{
			name: "Error: Missing extensions",
			input: `
dir: ./
`,
			wantErr:     true,
			errContains: "a least one file extension is needed",
		},
		{
			name: "Error: Missing command",
			input: `
dir: ./
extensions:
- .go
`,
			wantErr:     true,
			errContains: "command is needed for reactions",
		},
		{
			name: "Error: Invalid Path",
			input: `
dir: shall/fail
extensions:
- .go
`,
			wantErr:     true,
			errContains: "invalid path",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := unmarshallYAMLContent([]byte(tt.input), len(tt.input))

			if (err != nil) != tt.wantErr {
				t.Fatalf("unmarshallYAMLContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && err != nil {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("Error message mismatch\n got:  %q\n want: %q", err.Error(), tt.errContains)
				}
			}
		})
	}
}
