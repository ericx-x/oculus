package config

import (
	"io"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

const (
	dir         string = "./config.yaml"
	confExample string = `path: path/to/scan
command:
  - cmd
  - args1
  - args2`
)

type Config struct {
	Path    string   `yaml:"path,omitempty"`
	Command []string `yaml:"command,flow"`
}

func NewConf() {
	file, err := os.Create("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	if _, err = file.Write([]byte(confExample)); err != nil {
		log.Fatal(err)
	}
}

func Reader() *Config {
	file, err := os.Open(dir)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	data := make([]byte, 100)
	n, err := file.Read(data)
	if err != nil {
		if err == io.EOF {
			log.Println("No config found")
		} else {
			log.Fatal(err)
		}
	}

	conf := Config{}
	if err := yaml.Unmarshal(data[:n], &conf); err != nil {
		log.Print(err)
	}

	return &conf
}
