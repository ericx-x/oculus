package config

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	dir         string = "./config.yaml"
	confExample string = `path: path/to/scan
command:
  - cmd
  - arg1
  - arg2`
)

type Config struct {
	Path    string   `yaml:"path,omitempty"`
	Command []string `yaml:"command,flow"`
}

func NewConf() error {
	file, err := os.Create(dir)
	if err != nil {
		return err
	}
	defer file.Close()

	if _, err = file.Write([]byte(confExample)); err != nil {
		return err
	}
	return nil
}

func Reader() (*Config, error) {
	file, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data := make([]byte, 100)
	n, err := file.Read(data)
	if err != nil {
		if err == io.EOF {
			log.Println("No config found")
		} else {
			return nil, err
		}
	}

	conf := Config{}
	if err := yaml.Unmarshal(data[:n], &conf); err != nil {
		return nil, err
	}
	if fs.ValidPath(conf.Path) {
		return nil, fmt.Errorf("Invalid path %s", conf.Path)
	}

	return &conf, nil
}
