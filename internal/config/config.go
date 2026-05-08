package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Provider              string   `yaml:"provider"`
	Model                 string   `yaml:"model"`
	BaseURL               string   `yaml:"base_url"`
	BatchSize             int      `yaml:"batch_size"`
	RequestTimeoutSeconds int      `yaml:"request_timeout_seconds"`
	APIKeys               []string `yaml:"api_keys"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
