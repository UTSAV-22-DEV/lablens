package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkloadReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.json")
	data := `{
		"zero": {"replicas":1,"cpu":0,"memory":0},
		"active": {"replicas":1,"cpu":9},
		"idle": {"replicas":0,"cpu":0,"memory":null}
	}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	models, err := loadWorkloads(path)
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	printReport(&out, models, nil)
	got := strings.Join(strings.Fields(out.String()), " ")
	if !strings.HasSuffix(got, "active 1 9 unknown INCOMPLETE idle 0 0 unknown STOPPED zero 1 0 0 MiB PASS") {
		t.Error(got)
	}
	out.Reset()
	printReport(&out, models, []string{"zero", "absent"})
	got = strings.Join(strings.Fields(out.String()), " ")
	if !strings.HasSuffix(got, "RESULT zero 1 0 0 MiB PASS absent - - - MISSING") {
		t.Error(got)
	}
}

func TestLoadErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.json")
	if _, err := loadWorkloads(path); !os.IsNotExist(err) {
		t.Errorf("expected missing file error, got %v", err)
	}
	for _, data := range []string{
		`{`, `[]`, `null`, `{"a":null}`, `{"a":{"cpu":0}}`,
		`{"a":{"replicas":1,"cpu":null}}`, `{"a":{"replicas":1,"cpu":"2"}}`,
		`{" ":{"replicas":1,"cpu":2}}`,
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := loadWorkloads(path); err == nil {
			t.Errorf("accepted invalid input %s", data)
		}
	}
}
