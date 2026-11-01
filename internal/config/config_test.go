package config

import (
	"os"
	"path/filepath"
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
			name: "Success: Single valid rule",
			input: `
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "**/*.go"
    events: ["modify", "create"]
    debounce_ms: 300
    command: "go build ./..."
    timeout_seconds: 30
`,
			wantErr: false,
		},
		{
			name: "Success: Unexpected rule requires no command",
			input: `
rules:
  - name: "Security Watcher"
    enabled: true
    pattern: "config/**/*.env"
    events: ["modify", "delete"]
    unexpected: true
`,
			wantErr: false,
		},
		{
			name: "Success: Full config with ignore and logging",
			input: `
daemon:
  enabled: true
  pid_file: "./.oculus.pid"
  work_dir: "."
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "**/*.go"
    events: ["modify", "create"]
    debounce_ms: 300
    command: "go build -o ./bin/app main.go"
    timeout_seconds: 30
  - name: "Docker Rebuild"
    enabled: true
    pattern: "**/Dockerfile*"
    events: ["modify"]
    debounce_ms: 1000
    command: "docker build -t my-app:latest ."
    timeout_seconds: 120
ignore:
  - "**/.git/**"
  - "**/node_modules/**"
  - "**/*.tmp"
logging:
  enabled: true
  path: "./logs/oculus.log"
  level: "info"
  format: "json"
  include_pid: true
  rotation:
    max_size_mb: 10
    max_backups: 5
    compress: true
notifications:
  enabled: true
  trigger_on: "unexpected"
  email:
    enabled: false
    smtp_host: "smtp.gmail.com"
    smtp_port: 587
    username: "alerts@example.com"
    password: "${SMTP_PASSWORD}"
    from: "Oculus Alerts <alerts@example.com>"
    to:
      - "admin@example.com"
  webhooks:
    - name: "Slack Security Channel"
      enabled: false
      url: "https://hooks.slack.com/services/XXX/YYY/ZZZ"
`,
			wantErr: false,
		},
		{
			name: "Error: No rules defined",
			input: `
daemon:
  enabled: false
`,
			wantErr:     true,
			errContains: "at least one rule is required",
		},
		{
			name: "Error: Rule missing pattern",
			input: `
rules:
  - name: "No Pattern"
    enabled: true
    command: "echo hi"
`,
			wantErr:     true,
			errContains: "pattern is required",
		},
		{
			name: "Error: Rule missing command and not unexpected",
			input: `
rules:
  - name: "No Command"
    enabled: true
    pattern: "**/*.go"
`,
			wantErr:     true,
			errContains: "command is required",
		},
		{
			name: "Error: Invalid glob pattern in rule",
			input: `
rules:
  - name: "Invalid Rule"
    enabled: true
    pattern: "[a-"
    command: "echo hi"
`,
			wantErr:     true,
			errContains: "bad glob pattern",
		},
		{
			name: "Error: Empty ignore pattern",
			input: `
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
ignore:
  - "   "
`,
			wantErr:     true,
			errContains: "invalid ignore pattern: empty pattern",
		},
		{
			name: "Error: Invalid glob pattern in ignore",
			input: `
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "**/*.go"
    command: "go build ./..."
ignore:
  - "[a-"
`,
			wantErr:     true,
			errContains: "bad glob pattern",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf, err := unmarshallYAMLContent([]byte(tt.input), len(tt.input))

			if (err != nil) != tt.wantErr {
				t.Fatalf("unmarshallYAMLContent() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && err != nil {
				if !strings.Contains(err.Error(), tt.errContains) {
					t.Errorf("Error message mismatch\n got:  %q\n want: %q", err.Error(), tt.errContains)
				}
			}

			if !tt.wantErr && conf == nil {
				t.Errorf("Expected non-nil config on success")
			}
		})
	}
}

func TestGenerateAndProcessConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working dir: %v", err)
	}
	defer os.Chdir(origWd)

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir to temp dir: %v", err)
	}

	// Create the directories referenced by the default template
	if err := os.MkdirAll("internal", 0755); err != nil {
		t.Fatalf("failed to create internal dir: %v", err)
	}
	if err := os.MkdirAll("core/oculus", 0755); err != nil {
		t.Fatalf("failed to create core/oculus dir: %v", err)
	}

	if err := GenerateNewConfig(); err != nil {
		t.Fatalf("GenerateNewConfig() failed: %v", err)
	}

	conf, err := ProcessConfigFile()
	if err != nil {
		t.Fatalf("ProcessConfigFile() failed: %v", err)
	}

	if len(conf.Rules) == 0 {
		t.Errorf("expected at least one rule in generated config, got 0")
	}
	if len(conf.Ignore) == 0 {
		t.Errorf("expected ignore patterns in generated config, got 0")
	}
}

func TestReadFileContent_Empty(t *testing.T) {
	tmpDir := t.TempDir()
	emptyFile := filepath.Join(tmpDir, "empty.yaml")
	f, err := os.Create(emptyFile)
	if err != nil {
		t.Fatalf("failed to create file: %v", err)
	}
	defer f.Close()

	_, err = readFileContent(f)
	if err == nil {
		t.Errorf("expected error for empty file, got nil")
	}
}
