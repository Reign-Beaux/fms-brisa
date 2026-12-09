package app

import (
	"fms/internal/platform/config"
	"fms/internal/platform/config/source"
	"os"
	"path/filepath"
	"testing"
)

func devConfig(t *testing.T) config.Config {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod missing")
		}
		dir = parent
	}
	if _, err := os.Stat(filepath.Join(dir, "config/config.dev.yaml")); os.IsNotExist(err) {
		t.Skip("config.dev.yaml missing")
	}
	t.Setenv("ENV", "dev")
	t.Setenv("APP_ENV", "dev")
	c, err := source.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}
