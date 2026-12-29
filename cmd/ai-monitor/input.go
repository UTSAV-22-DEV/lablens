package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func loadWorkloads(path string) (map[string]Workload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Pointers distinguish missing fields from explicit zero values.
	var input map[string]struct {
		Replicas *int `json:"replicas"`
		CPU      *int `json:"cpu"`
		Memory   *int `json:"memory"`
	}
	if err := json.Unmarshal(data, &input); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if input == nil {
		return nil, fmt.Errorf("%s: expected a JSON object keyed by model name", path)
	}

	models := make(map[string]Workload, len(input))
	for name, w := range input {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("%s: model name cannot be blank", path)
		}
		if w.Replicas == nil || w.CPU == nil {
			return nil, fmt.Errorf("%s: model %q requires replicas and cpu", path, name)
		}
		models[name] = Workload{Replicas: *w.Replicas, CPU: *w.CPU, Memory: w.Memory}
	}
	return models, nil
}
