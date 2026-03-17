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
	configContentExample string = `dir: path/to/scan
extensions: 
  - .go
  - .rs
  - .txt
ignore-dir:
  - .git
  - .node_modules
command:
  - cmd
  - arg1
  - arg2
  `
)

type Config struct {
	Dir        string   `yaml:"dir,omitempty"`
	Extensions []string `yaml:"extensions,flow"`
	IgnoreDir  []string `yaml:"ignore-dir,flow"`
	Command    []string `yaml:"command,flow"`
}

// Write the content template
func writeContentExample(f *os.File) error {
	if _, err := f.Write([]byte(configContentExample)); err != nil {
		return err
	}

	return nil
}

// Validate if a configuration file exists and then creates a new one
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

func unmarshallYAMLContent(bf []byte, n int) (*Config, error) {
	conf := Config{}

	if err := yaml.Unmarshal(bf[:n], &conf); err != nil {
		return nil, err
	}

	if fs.ValidPath(conf.Dir) {
		return nil, fmt.Errorf("invalid path %v", conf.Dir)
	}

	if len(conf.Extensions) == 0 {
		return nil, fmt.Errorf("a least one file extension is needed")
	}

	if len(conf.Command) == 0 {
		return nil, fmt.Errorf("command is needed for reactions")
	}

	return &conf, nil
}

func readFileContent(f *os.File) (*Config, error) {
	buffer := make([]byte, 1024)

	n, err := f.Read(buffer)
	if err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("No content found %v \n", err.Error())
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
