package config

import (
	"fmt"
	"io"
	"os"
)

const (
	configDir            string = "./oculus.yaml"
	configContentExample string = `to-scan:
  directories:
    - internal
  files:
    - Dockerfile
extensions:
  - .go
  - .txt
ignore-dir:
  - .git
  - test
  - node_modules
command:
  - echo
  - "Work"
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
