package main

import "testing"

func intPtr(value int) *int {
	return &value
}

func TestEvaluate(t *testing.T) {

	tests := []struct {
		name     string
		workload Workload
		exists   bool
		want     string
	}{
		{"high CPU with unknown memory", Workload{1, 9, nil}, true, "INCOMPLETE"},
		{"invalid before limits", Workload{-1, 9, intPtr(8193)}, true, "INVALID"},
		{"stopped before limits", Workload{0, 9, intPtr(8193)}, true, "STOPPED"},
		{"invalid before stopped", Workload{0, 9, intPtr(-1)}, true, "INVALID"},
		{
			"healthy model",
			Workload{2, 4, intPtr(4096)},
			true,
			"PASS",
		},
		{
			"stopped model",
			Workload{0, 0, intPtr(0)},
			true,
			"STOPPED",
		},
		{
			"missing model",
			Workload{},
			false,
			"MISSING",
		},
		{
			"negative replicas",
			Workload{-1, 2, intPtr(1024)},
			true,
			"INVALID",
		},
		{
			"negative CPU",
			Workload{1, -1, intPtr(1024)},
			true,
			"INVALID",
		},
		{
			"negative memory",
			Workload{1, 2, intPtr(-1)},
			true,
			"INVALID",
		},
		{
			"memory exceeded",
			Workload{1, 4, intPtr(8193)},
			true,
			"MEMORY_EXCEEDED",
		},
		{
			"CPU exceeded",
			Workload{1, 9, intPtr(4096)},
			true,
			"CPU_EXCEEDED",
		},
		{
			"missing memory",
			Workload{1, 2, nil},
			true,
			"INCOMPLETE",
		},
		{
			"exact resource limits",
			Workload{1, 8, intPtr(8192)},
			true,
			"PASS",
		},
		{
			"zero memory measurement",
			Workload{1, 2, intPtr(0)},
			true,
			"PASS",
		},
		{
			"multiple resource violations",
			Workload{3, 12, intPtr(16384)},
			true,
			"MULTIPLE_VIOLATIONS",
		},
	}

	for _, tc := range tests {

		t.Run(tc.name, func(t *testing.T) {

			got := evaluate(tc.workload, tc.exists)

			if got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
