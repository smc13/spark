package main

import (
	"errors"
	"os"
	"strings"

	"github.com/pelletier/go-toml"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Immediate bool        `yaml:"immediate" toml:"immediate"`
	Tasks     []WatchTask `yaml:"tasks" toml:"tasks"`
}

type ConfigUnmarshaler func(data []byte, v interface{}) error

type configLoader struct {
	paths       []string
	ext         []string
	unmarshaler ConfigUnmarshaler
}

var configs = []configLoader{
	{
		paths:       []string{"spark.toml", ".spark.toml", "spark.config.toml"},
		ext:         []string{".toml"},
		unmarshaler: toml.Unmarshal,
	},
	{
		paths:       []string{"spark.yaml", ".spark.yaml", "spark.config.yaml"},
		ext:         []string{".yaml", ".yml"},
		unmarshaler: yaml.Unmarshal,
	},
}

func loadConfig(configFile string) (*Config, string, error) {
	if configFile == "" {
		return loadConfigFromFiles()
	}

	// find the unmarshaler based on the file extension
	var loader *configLoader
	for _, cl := range configs {
		for _, ext := range cl.ext {
			if strings.HasSuffix(configFile, ext) {
				loader = &cl
				break
			}
		}
		if loader != nil {
			break
		}
	}

	if loader == nil {
		return nil, configFile, errors.New("unsupported configuration file format")
	}

	config, err := loadConfigFromFile(configFile, loader.unmarshaler)
	return config, configFile, err
}

func loadConfigFromFiles() (*Config, string, error) {
	for _, cl := range configs {
		// attempt to load the first file that we can find
		for _, path := range cl.paths {
			if _, err := os.Stat(path); err == nil {
				config, err := loadConfigFromFile(path, cl.unmarshaler)
				return config, path, err
			}
		}
	}

	return nil, "", errors.New("no valid configuration file found")
}

func loadConfigFromFile(file string, unmarshaler ConfigUnmarshaler) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := unmarshaler(data, &config); err != nil {
		return nil, err
	}

	if len(config.Tasks) == 0 {
		return nil, errors.New("configuration file is empty or invalid")
	}

	return &config, nil
}
