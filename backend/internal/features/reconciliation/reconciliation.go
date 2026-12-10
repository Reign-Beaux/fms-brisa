package reconciliation

import (
	"fms/internal/features/reconciliation/commands/createbalancecheck"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/features/reconciliation/queries/getreconciliation"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(repo domain.Repository) *Feature { return &Feature{repo} }
func (f *Feature) Routes() []string {
	return []string{"POST /api/balance-checks", "GET /api/reconciliation"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], createbalancecheck.REST(f.repo))
	m.HandleFunc(f.Routes()[1], getreconciliation.REST(f.repo))
}
