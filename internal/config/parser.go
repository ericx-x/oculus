package config

import (
	"fmt"
	"io/fs"

	"gopkg.in/yaml.v3"
)

type Config struct {
	ToScan struct {
		Directories []string `yaml:"directories,flow"`
		Files       []string `yaml:"files,flow,omitempty"`
	}
	Extensions []string `yaml:"extensions,flow"`
	IgnoreDir  []string `yaml:"ignore-dir,flow"`
	Command    []string `yaml:"command,flow"`
}

func unmarshallYAMLContent(bf []byte, n int) (*Config, error) {
	conf := Config{}

	if err := yaml.Unmarshal(bf[:n], &conf); err != nil {
		return nil, err
	}

	for _, v := range conf.ToScan.Directories {
		if fs.ValidPath(v) {
			return nil, fmt.Errorf("invalid path %v", v)
		}
	}

	if len(conf.Extensions) == 0 {
		return nil, fmt.Errorf("a least one file extension is needed")
	}

	if len(conf.Command) == 0 {
		return nil, fmt.Errorf("command is needed for reactions")
	}

	return &conf, nil
}
