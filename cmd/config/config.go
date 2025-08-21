package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Bot struct {
		Token     string `yaml:"token"`
		ServerURL string `yaml:"server_url"`
	} `yaml:"bot"`
	Scrapper struct {
		ServerURL  string `yaml:"server_url"`
		NumWorkers int    `yaml:"num_workers"`
	} `yaml:"scrapper"`
	DB struct {
		DSN       string `yaml:"source"`
		BatchSize uint64 `yaml:"batch_size"`
	} `yaml:"DB"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}
