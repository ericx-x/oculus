package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ScanConfig defines the target directories and files to scan.
type ScanConfig struct {
	Directories []string `yaml:"directories,omitempty"`
	Files       []string `yaml:"files,omitempty"`
}

// Config holds the complete Oculus configuration settings.
type Config struct {
	ToScan     ScanConfig `yaml:"to-scan"`
	Extensions []string   `yaml:"extensions"`
	IgnoreDir  []string   `yaml:"ignore-dir"`
	Command    []string   `yaml:"command"`
}

// unmarshallYAMLContent parses raw YAML bytes and validates the configuration fields.
func unmarshallYAMLContent(bf []byte, n int) (*Config, error) {
	conf := Config{}

	if err := yaml.Unmarshal(bf[:n], &conf); err != nil {
		return nil, err
	}

	if len(conf.ToScan.Directories) == 0 && len(conf.ToScan.Files) == 0 {
		return nil, fmt.Errorf("at least one directory or file to scan is needed")
	}

	for _, dir := range conf.ToScan.Directories {
		if dir == "" {
			return nil, fmt.Errorf("invalid path: empty directory path")
		}
		info, err := os.Stat(dir)
		if err != nil {
			return nil, fmt.Errorf("invalid path %v: %w", dir, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("invalid path %v: expected a directory", dir)
		}
	}

	for _, file := range conf.ToScan.Files {
		if file == "" {
			return nil, fmt.Errorf("invalid path: empty file path")
		}
		info, err := os.Stat(file)
		if err != nil {
			return nil, fmt.Errorf("invalid path %v: %w", file, err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("invalid path %v: expected a file", file)
		}
	}

	if len(conf.Extensions) == 0 {
		return nil, fmt.Errorf("at least one file extension is needed")
	}

	if len(conf.Command) == 0 {
		return nil, fmt.Errorf("command is needed for reactions")
	}

	return &conf, nil
}
