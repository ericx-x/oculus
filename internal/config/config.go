package config

import (
	"fmt"
	"io"
	"os"
)

const (
	configDir            string = "./oculus.yaml"
	configContentExample string = `
daemon:
  enabled: false
  pid_file: "./.oculus.pid"
  work_dir: "."
rules:
  - name: "Go Hot-Reload"
    enabled: true
    pattern: "./internal/**/*.go"
    events: ["modify", "create"]
    debounce_ms: 300
    command: "go build -o ./bin/app ./core/oculus/main.go"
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
`
)

// writeContentExample writes the configuration example template into the specified file.
func writeContentExample(f *os.File) error {
	if _, err := f.Write([]byte(configContentExample)); err != nil {
		return err
	}

	return nil
}

// GenerateNewConfig creates a new configuration file with default settings.
func GenerateNewConfig() error {
	f, err := os.Create(configDir)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := writeContentExample(f); err != nil {
		return err
	}

	return nil
}

// readFileContent reads and parses the configuration from an open file.
func readFileContent(f *os.File) (*Config, error) {
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("no content found in config file")
	}

	conf, err := unmarshallYAMLContent(data, len(data))
	if err != nil {
		return nil, err
	}

	return conf, nil
}

// ProcessConfigFile opens and processes the oculus.yaml configuration file.
func ProcessConfigFile() (*Config, error) {
	// TODO: generate a dir flag to read config from outside the workspace
	f, err := os.Open(configDir)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	fc, err := readFileContent(f)
	if err != nil {
		return nil, err
	}

	return fc, nil
}
