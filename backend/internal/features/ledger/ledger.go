package ledger

import (
	"fms/internal/features/ledger/domain"
	"fms/internal/features/ledger/queries/getledger"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(repo domain.Repository) *Feature    { return &Feature{repo: repo} }
func (f *Feature) Routes() []string          { return []string{"GET /api/ledger"} }
func (f *Feature) Register(m *http.ServeMux) { m.HandleFunc(f.Routes()[0], getledger.REST(f.repo)) }
