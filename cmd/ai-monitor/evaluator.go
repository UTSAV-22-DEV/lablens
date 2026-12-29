package main

type Workload struct {
	Replicas int
	CPU      int
	Memory   *int
}

const (
	MaxCPU    = 8
	MaxMemory = 8192
)

func evaluate(w Workload, exists bool) string {

	if !exists {
		return "MISSING"
	}

	if w.Replicas < 0 || w.CPU < 0 {
		return "INVALID"
	}

	if w.Memory != nil && *w.Memory < 0 {
		return "INVALID"
	}

	if w.Replicas == 0 {
		return "STOPPED"
	}

	if w.Memory == nil {
		return "INCOMPLETE"
	}

	if w.CPU > MaxCPU && *w.Memory > MaxMemory {
		return "MULTIPLE_VIOLATIONS"
	}

	if *w.Memory > MaxMemory {
		return "MEMORY_EXCEEDED"
	}

	if w.CPU > MaxCPU {
		return "CPU_EXCEEDED"
	}

	return "PASS"
}
