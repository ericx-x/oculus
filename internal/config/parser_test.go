package config

import (
	"strings"
	"testing"
)

// TestUnmarshallYAMLContent_DisabledRules verifies that rules with enabled: false
// are not subject to command/pattern validation, since the watcher skips them at runtime.
// This test exposes the bug: the parser currently validates ALL rules regardless of
// their enabled state, causing valid configs with disabled placeholder rules to be rejected.
func TestUnmarshallYAMLContent_DisabledRules(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantErr     bool
		errContains string
		// wantRules is the number of rules expected in the parsed config (nil = don't check)
		wantRules *int
	}{
		{
			// BUG: parser rejects a config where a disabled rule has no command.
			// The watcher skips disabled rules, so they should not require a command.
			name: "Bug: Disabled rule without command should not fail validation",
			input: `
rules:
  - name: "Active Rule"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
  - name: "Disabled Placeholder"
    enabled: false
    pattern: "**/*.sh"
`,
			wantErr: false,
		},
		{
			// BUG: parser rejects a config where a disabled rule has no pattern.
			// A disabled rule is a no-op at runtime; requiring a valid pattern is
			// unnecessarily strict and breaks valid "work in progress" configurations.
			name: "Bug: Disabled rule without pattern should not fail validation",
			input: `
rules:
  - name: "Active Rule"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
  - name: "Disabled WIP"
    enabled: false
    command: "echo placeholder"
`,
			wantErr: false,
		},
		{
			// BUG: a config consisting solely of disabled rules currently passes the
			// "at least one rule" check (rules slice is non-empty) but all rules are
			// inert at runtime. Depending on desired behavior this may be acceptable,
			// but the validation is inconsistent: it validates the disabled rules'
			// fields while ignoring that none will ever execute.
			name: "Bug: Only disabled rules — no effective rule, but passes rules count check",
			input: `
rules:
  - name: "Disabled Only"
    enabled: false
    pattern: "**/*.go"
    command: "echo hi"
`,
			wantErr: false, // current behavior: passes; no enabled rule does anything
		},
		{
			// Enabled rules must still be fully validated.
			name: "Enabled rule missing command must still error",
			input: `
rules:
  - name: "Broken Enabled Rule"
    enabled: true
    pattern: "**/*.go"
`,
			wantErr:     true,
			errContains: "command is required",
		},
		{
			// Enabled rules with a bad pattern must still error.
			name: "Enabled rule with invalid pattern must still error",
			input: `
rules:
  - name: "Bad Pattern"
    enabled: true
    pattern: "[a-"
    command: "echo hi"
`,
			wantErr:     true,
			errContains: "bad glob pattern",
		},
		{
			// Mixed config: one enabled (valid), one disabled (missing command).
			// After the fix, this should succeed because the disabled rule is skipped.
			name: "Mixed: valid enabled + disabled without command — should succeed after fix",
			input: `
rules:
  - name: "Go Build"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
  - name: "Future Feature"
    enabled: false
    pattern: "**/feature/**"
`,
			wantErr: false,
		},
		{
			// A disabled rule with an invalid glob pattern: the parser currently
			// validates it and returns an error. After the fix it should be skipped.
			name: "Bug: Disabled rule with invalid glob should not fail validation",
			input: `
rules:
  - name: "Active"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
  - name: "Disabled Invalid Pattern"
    enabled: false
    pattern: "[bad-"
    command: "echo hi"
`,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf, err := unmarshallYAMLContent([]byte(tt.input), len(tt.input))

			if (err != nil) != tt.wantErr {
				t.Fatalf("unmarshallYAMLContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && err != nil && tt.errContains != "" {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("error message mismatch\n got:  %q\n want: %q", err.Error(), tt.errContains)
				}
			}

			if !tt.wantErr && conf == nil {
				t.Errorf("expected non-nil config on success")
			}

			if tt.wantRules != nil && conf != nil && len(conf.Rules) != *tt.wantRules {
				t.Errorf("rule count mismatch: got %d, want %d", len(conf.Rules), *tt.wantRules)
			}
		})
	}
}
