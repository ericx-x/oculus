package config

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	configDir            string = "./oculus.yaml"
	configContentExample string = `path: path/to/scan
command:
  - cmd
  - arg1
  - arg2`
)

type Config struct {
	Path    string   `yaml:"path,omitempty"`
	Command []string `yaml:"command,flow"`
}

// Write the content template
func writeContentExample(file *os.File) error {
	if _, err := file.Write([]byte(configContentExample)); err != nil {
		return err
	}

	return nil
}

// Validate if a configuration file exists and then creates a new one
func GenerateNewConfig() error {
	file, err := os.Create(configDir)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := writeContentExample(file); err != nil {
		return err
	}

	return nil
}

func unmarshallYAMLContent(data []byte, n int) (*Config, error) {
	conf := Config{}
	if err := yaml.Unmarshal(data[:n], &conf); err != nil {
		return nil, err
	}

	if fs.ValidPath(conf.Path) {
		return nil, fmt.Errorf("Invalid path %s", conf.Path)
	}

	return &conf, nil
}

func validateFileContent(file *os.File) (*Config, error) {
	buffer := make([]byte, 100)

	n, err := file.Read(buffer)
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("No configuration found")
		} else {
			return nil, err
		}
	}

	conf, err := unmarshallYAMLContent(buffer, n)
	if err != nil {
		return nil, err
	} else {
		return conf, nil
	}
}

func ProcessConfigFile() (*Config, error) {
	file, err := os.Open(configDir)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	configData, err := validateFileContent(file)
	if err != nil {
		return nil, err
	}

	return configData, nil
}

// TODO: Ignore directories and scan for extentions
