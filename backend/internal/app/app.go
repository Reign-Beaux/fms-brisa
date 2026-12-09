package app

import (
	"context"
	"fms/internal/platform/config"
	"fms/internal/platform/health"
	"fms/internal/platform/postgres"
	"fms/internal/platform/rest"
	"fms/internal/store/sqlcgen"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
)

type Feature interface {
	Register(*http.ServeMux)
	Routes() []string
}
type App struct {
	pool    *pgxpool.Pool
	mux     *http.ServeMux
	handler http.Handler
	routes  []string
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	p, err := postgres.Open(ctx, cfg.Database.DSN)
	if err != nil {
		return nil, err
	}
	if err = postgres.Migrate(ctx, p); err != nil {
		p.Close()
		return nil, err
	}
	m := http.NewServeMux()
	f := health.New(sqlcgen.New(p))
	f.Register(m)
	return &App{p, m, rest.Logging(m), f.Routes()}, nil
}
func (a *App) Handler() http.Handler { return a.handler }
func (a *App) Mux() *http.ServeMux   { return a.mux }
func (a *App) Routes() []string      { return append([]string(nil), a.routes...) }
func (a *App) Close()                { a.pool.Close() }
func Run(ctx context.Context, cfg config.Config) error {
	a, err := New(ctx, cfg)
	if err != nil {
		return err
	}
	defer a.Close()
	return rest.Serve(ctx, fmt.Sprintf(":%d", cfg.Server.Port), a.Handler())
}
