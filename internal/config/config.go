package config

import (
	"fmt"
	"io"
	"os"
)

const (
	configDir            string = "./oculus.yaml"
	configContentExample string = ``
)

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
