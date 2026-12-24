package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

// Load parses the file. Each command initializes only the services it uses.
func Load(path string) (*Configure, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file failed: %w", err)
	}
	var conf Configure
	if err := yaml.Load(data, &conf); err != nil {
		return nil, fmt.Errorf("load yaml file failed: %w", err)
	}
	return &conf, nil
}
