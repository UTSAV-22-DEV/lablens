package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	want := Config{MaxCPU: 8, MaxMemory: 8192}
	if got := defaultConfig(); got != want {
		t.Errorf("defaultConfig() = %+v, want %+v", got, want)
	}
}

func writeConfig(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	for _, tc := range []struct {
		name string
		data string
		want Config
	}{
		{"empty object", `{}`, defaultConfig()},
		{"both limits", `{"max_cpu":4,"max_memory":16384}`, Config{4, 16384}},
		{"CPU only", `{"max_cpu":16}`, Config{16, 8192}},
		{"memory only", `{"max_memory":4096}`, Config{8, 4096}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := loadConfig(writeConfig(t, tc.data))
			if err != nil || got != tc.want {
				t.Errorf("got %+v, %v, want %+v, nil", got, err, tc.want)
			}
		})
	}
}

func TestConfigPath(t *testing.T) {
	if got, err := loadConfig(""); err != nil || got != defaultConfig() {
		t.Errorf("expected defaults without a path, got %+v, %v", got, err)
	}
	path := filepath.Join(t.TempDir(), "missing.json")
	if _, err := loadConfig(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected missing file error, got %v", err)
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, data := range []string{
		`{"max_cpu":0}`, `{"max_memory":0}`,
		`{"max_cpu":-1}`, `{"max_memory":-1}`,
		`{"max_cpu":null}`, `{"max_memory":null}`,
		`{"max_cpu":1.5}`, `{"max_memory":"8192"}`,
		`{"max_cpu":4,"max_mem":8192}`, `{"MAX_CPU":8}`,
		`null`, `[]`, `{`, `{} {}`, ``,
	} {
		path := writeConfig(t, data)
		if _, err := loadConfig(path); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("expected error with file path for %q, got %v", data, err)
		}
	}
}
