package app

import (
	"context"
	"fms/internal/features/accountmovements"
	"fms/internal/features/accounts"
	"fms/internal/features/banks"
	"fms/internal/features/creditcardmovements"
	"fms/internal/features/creditcards"
	"fms/internal/features/ledger"
	"fms/internal/features/movementtypes"
	"fms/internal/features/reconciliation"
	"fms/internal/features/services"
	"fms/internal/features/users"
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
	q := sqlcgen.New(p)
	f := health.New(q)
	f.Register(m)
	store := users.NewStore(q)
	uf := users.New(store, cfg.Auth.CookieSecure)
	uf.Register(m)
	routes := append(f.Routes(), uf.Routes()...)
	for _, feature := range []Feature{reconciliation.New(reconciliation.NewStore(q)), ledger.New(ledger.NewStore(q)), creditcardmovements.New(creditcardmovements.NewStore(p, q)), accountmovements.New(accountmovements.NewStore(p, q)), accounts.New(accounts.NewStore(q)), creditcards.New(creditcards.NewStore(q)), banks.New(banks.NewStore(q)), services.New(services.NewStore(q)), movementtypes.New(movementtypes.NewStore(q))} {
		feature.Register(m)
		routes = append(routes, feature.Routes()...)
	}
	public := map[string]bool{}
	for _, route := range uf.Routes() {
		public[route] = true
	}
	return &App{p, m, rest.Logging(rest.CurrentUser(store, public)(m)), routes}, nil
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
