package main

import "fmt"

func intPtr(value int) *int {
	return &value
}

func main() {

	models := map[string]Workload{
		"llama": {
			Replicas: 2,
			CPU:      4,
			Memory:   intPtr(8192),
		},
		"deepseek": {
			Replicas: 0,
			CPU:      0,
			Memory:   intPtr(0),
		},
		"mistral": {
			Replicas: 1,
			CPU:      6,
			Memory:   intPtr(12288),
		},
		"gemma": {
			Replicas: 1,
			CPU:      10,
			Memory:   intPtr(4096),
		},
		"phi": {
			Replicas: 1,
			CPU:      2,
			Memory:   nil,
		},
		"falcon": {
			Replicas: -1,
			CPU:      2,
			Memory:   intPtr(1024),
		},
		"codellama": {
			Replicas: 3,
			CPU:      12,
			Memory:   intPtr(16384),
		},
	}

	names := []string{
		"llama",
		"deepseek",
		"qwen",
		"mistral",
		"gemma",
		"phi",
		"falcon",
		"codellama",
	}

	fmt.Println("LabLens - AI Resource Monitor")
	fmt.Println()

	fmt.Printf("%-12s %-10s %-8s %-12s %s\n",
		"MODEL", "REPLICAS", "CPU", "MEMORY", "RESULT")

	for _, name := range names {

		workload, exists := models[name]

		result := evaluate(workload, exists)

		if !exists {
			fmt.Printf("%-12s %-10s %-8s %-12s %s\n",
				name, "-", "-", "-", result)
			continue
		}

		memory := "unknown"

		if workload.Memory != nil {
			memory = fmt.Sprintf("%d MiB", *workload.Memory)
		}

		fmt.Printf("%-12s %-10d %-8d %-12s %s\n",
			name,
			workload.Replicas,
			workload.CPU,
			memory,
			result,
		)
	}
}
