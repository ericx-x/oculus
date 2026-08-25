package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnmarshallYAMLContent_Validation(t *testing.T) {
	// Create temporary directory and file for testing valid paths
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "sample.txt")
	if err := os.WriteFile(tmpFile, []byte("content"), 0644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	tests := []struct {
		name        string
		input       string
		wantErr     bool
		errContains string
	}{
		{
			name: "Success: Valid directories, files, and ignore patterns",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
  files:
    - ` + tmpFile + `
  ignore:
    - "**/.git/**"
    - "**/node_modules/**"
    - "**/*.tmp"
extensions:
  - .go
  - .txt
command:
  - echo
  - "Hello"
`,
			wantErr: false,
		},
		{
			name: "Success: Valid directories only",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr: false,
		},
		{
			name: "Success: Valid files only",
			input: `
to-scan:
  files:
    - ` + tmpFile + `
extensions:
  - .txt
command:
  - echo
  - "Hello"
`,
			wantErr: false,
		},
		{
			name: "Success: Full config with rules from docs",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
  files:
    - ` + tmpFile + `
  ignore:
    - "**/.git/**"
    - "**/node_modules/**"
    - "**/*.tmp"
daemon:
  enabled: true
  pid_file: "./.oculus.pid"
  work_dir: "."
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
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "**/*.go"
    events: ["modify", "create"]
    debounce_ms: 300
    command: "go build -o ./bin/app main.go"
    timeout_seconds: 30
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
			name: "Error: Missing to-scan",
			input: `
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "at least one directory or file to scan is needed",
		},
		{
			name: "Error: Missing extensions when no rules",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "at least one file extension is needed",
		},
		{
			name: "Error: Missing command when no rules",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
extensions:
  - .go
`,
			wantErr:     true,
			errContains: "command is needed for reactions",
		},
		{
			name: "Error: Invalid directory path (does not exist)",
			input: `
to-scan:
  directories:
    - non/existent/dir
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "invalid path non/existent/dir",
		},
		{
			name: "Error: Empty directory path",
			input: `
to-scan:
  directories:
    - ""
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "invalid path: empty directory path",
		},
		{
			name: "Error: Directory path is actually a file",
			input: `
to-scan:
  directories:
    - ` + tmpFile + `
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "expected a directory",
		},
		{
			name: "Error: File path is actually a directory",
			input: `
to-scan:
  files:
    - ` + tmpDir + `
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "expected a file",
		},
		{
			name: "Error: Invalid file path (does not exist)",
			input: `
to-scan:
  files:
    - non/existent/file.txt
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "invalid path non/existent/file.txt",
		},
		{
			name: "Error: Empty file path",
			input: `
to-scan:
  files:
    - ""
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "invalid path: empty file path",
		},
		{
			name: "Error: Empty ignore pattern",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
  ignore:
    - "   "
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "invalid ignore pattern: empty pattern",
		},
		{
			name: "Error: Invalid glob pattern in ignore",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
  ignore:
    - "[a-"
extensions:
  - .go
command:
  - echo
  - "Hello"
`,
			wantErr:     true,
			errContains: "bad glob pattern",
		},
		{
			name: "Error: Invalid glob pattern in rules",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
rules:
  - name: "Invalid Rule"
    pattern: "[a-"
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
	// Temporarily change working directory to temp dir
	tmpDir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working dir: %v", err)
	}
	defer os.Chdir(origWd)

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir to temp dir: %v", err)
	}

	// Create internal directory and Dockerfile to satisfy default template paths
	if err := os.MkdirAll("internal", 0755); err != nil {
		t.Fatalf("failed to create internal dir: %v", err)
	}
	if err := os.WriteFile("Dockerfile", []byte("# test"), 0644); err != nil {
		t.Fatalf("failed to create Dockerfile: %v", err)
	}

	// Test GenerateNewConfig
	if err := GenerateNewConfig(); err != nil {
		t.Fatalf("GenerateNewConfig() failed: %v", err)
	}

	// Test ProcessConfigFile
	conf, err := ProcessConfigFile()
	if err != nil {
		t.Fatalf("ProcessConfigFile() failed: %v", err)
	}

	if len(conf.ToScan.Directories) != 1 || conf.ToScan.Directories[0] != "./internal" {
		t.Errorf("unexpected ToScan.Directories: %v", conf.ToScan.Directories)
	}
	if len(conf.ToScan.Files) != 1 || conf.ToScan.Files[0] != "Dockerfile" {
		t.Errorf("unexpected ToScan.Files: %v", conf.ToScan.Files)
	}
	if len(conf.ToScan.Ignore) != 3 {
		t.Errorf("unexpected ToScan.Ignore count: %v", conf.ToScan.Ignore)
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

