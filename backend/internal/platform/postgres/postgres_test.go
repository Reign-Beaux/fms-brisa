package postgres

import (
	"context"
	"fms/internal/platform/config/source"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationIntegration(t *testing.T) {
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
	cfg, err := source.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p, err := Open(ctx, cfg.Database.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for i := 0; i < 2; i++ {
		if err = Migrate(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	var version int
	if err = p.QueryRow(ctx, "SELECT max(version_id) FROM goose_db_version").Scan(&version); err != nil || version != 1 {
		t.Fatalf("version %d: %v", version, err)
	}
}
