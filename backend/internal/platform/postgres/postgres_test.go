package postgres

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"fms/internal/platform/config/source"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func devPool(t *testing.T) *pgxpool.Pool {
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
	cfg, err := source.Load(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Open(context.Background(), cfg.Database.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

func assertVersion(t *testing.T, p *pgxpool.Pool) {
	t.Helper()
	var version int
	if err := p.QueryRow(context.Background(), "SELECT max(version_id) FROM goose_db_version").Scan(&version); err != nil || version != 3 {
		t.Fatalf("version %d: %v", version, err)
	}
}

func TestMigrationIntegration(t *testing.T) {
	p := devPool(t)
	for i := 0; i < 2; i++ {
		if err := Migrate(context.Background(), p); err != nil {
			t.Fatal(err)
		}
	}
	assertVersion(t, p)
}

func TestMigrationRoundTripAndSeedIntegration(t *testing.T) {
	ctx := context.Background()
	admin := devPool(t)
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("fms_mig_test_%x", suffix)
	identifier := pgx.Identifier{name}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop test database: %v", err)
		}
	})
	cfg := admin.Config().Copy()
	cfg.ConnConfig.Database = name
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	// Independent pools model separate processes starting on an unmigrated database.
	other, err := pgxpool.NewWithConfig(ctx, cfg.Copy())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(other.Close)
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, pool := range []*pgxpool.Pool{p, other} {
		go func(pool *pgxpool.Pool) {
			<-start
			results <- Migrate(ctx, pool)
		}(pool)
	}
	close(start)
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatalf("concurrent migration: %v", err)
		}
	}
	assertVersion(t, p)
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		label, query string
		want         int
	}{
		{"users total", "SELECT count(*) FROM users", 2},
		{"users expected", "SELECT count(*) FROM users WHERE (name, lastname) IN (('Saul Antonio','Morquecho Cela'),('Brenda Lizbeth','Vazquez Tolentino'))", 2},
		{"accounts total", "SELECT count(*) FROM accounts", 1},
		{"cash", "SELECT count(*) FROM accounts WHERE account_type='cash' AND user_id IS NULL AND bank_id IS NULL AND account_number IS NULL", 1},
		{"movement types total", "SELECT count(*) FROM movement_types", 2},
		{"payment types", "SELECT count(*) FROM movement_types WHERE is_credit_card_payment AND ((name='Egreso por Pago a TDC' AND applies_to='account' AND direction='expense') OR (name='Pago a TDC' AND applies_to='credit_card' AND direction='income'))", 2},
		{"banks", "SELECT count(*) FROM banks", 0},
		{"services", "SELECT count(*) FROM services", 0},
	}
	for _, check := range checks {
		var count int
		if err := p.QueryRow(ctx, check.query).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != check.want {
			t.Errorf("%s: got %d, want %d", check.label, count, check.want)
		}
	}
	db := stdlib.OpenDBFromPool(p)
	provider, err := newProvider(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := p.QueryRow(ctx, `SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('banks','movement_types','services','users','accounts','balance_checks','credit_cards','account_movements','credit_card_movements')`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("tables remaining after down: %d", count)
	}
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	assertVersion(t, p)
}
