package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Path    string   `yaml:"path,omitempty"`
	Command []string `yaml:"command,flow"`
}

func Reader() {
	file, err := os.Open("./config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	data := make([]byte, 0, 30)
	log.Print(err)
	if n, err := file.Read(data); err != nil {
		if n == 0 {
			log.Print("No config found")
		}
	}

	conf := Config{}
	if err := yaml.Unmarshal(data, &conf); err != nil {
		log.Print(err)
	}
	fmt.Printf("%v", conf.Command)
}
