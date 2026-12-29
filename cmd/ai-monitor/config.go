package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config defines the resource limits for each workload.
type Config struct {
	MaxCPU    int `json:"max_cpu"`
	MaxMemory int `json:"max_memory"` // MiB
}

func defaultConfig() Config {
	return Config{
		MaxCPU:    MaxCPU,
		MaxMemory: MaxMemory,
	}
}

func loadConfig(path string) (Config, error) {
	cfg := defaultConfig()
	if path == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	// Omitted keys keep their defaults. Explicit null values appear as nil.
	var limits map[string]*int
	if err := json.Unmarshal(data, &limits); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if limits == nil {
		return Config{}, fmt.Errorf("%s: expected a JSON object", path)
	}

	for key, value := range limits {
		if key != "max_cpu" && key != "max_memory" {
			return Config{}, fmt.Errorf("%s: unknown configuration key %q", path, key)
		}
		if value == nil || *value <= 0 {
			return Config{}, fmt.Errorf("%s: %s must be a positive integer", path, key)
		}
		if key == "max_cpu" {
			cfg.MaxCPU = *value
		} else {
			cfg.MaxMemory = *value
		}
	}
	return cfg, nil
}
