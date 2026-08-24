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
			name: "Success: Valid directories and files",
			input: `
to-scan:
  directories:
    - ` + tmpDir + `
  files:
    - ` + tmpFile + `
extensions:
  - .go
  - .txt
ignore-dir:
  - .git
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
			name: "Error: Missing extensions",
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
			name: "Error: Missing command",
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

	if len(conf.ToScan.Directories) != 1 || conf.ToScan.Directories[0] != "internal" {
		t.Errorf("unexpected ToScan.Directories: %v", conf.ToScan.Directories)
	}
	if len(conf.ToScan.Files) != 1 || conf.ToScan.Files[0] != "Dockerfile" {
		t.Errorf("unexpected ToScan.Files: %v", conf.ToScan.Files)
	}
}
