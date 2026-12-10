package banks

import (
	"fms/internal/features/banks/commands/createbank"
	"fms/internal/features/banks/commands/deletebank"
	"fms/internal/features/banks/commands/updatebank"
	"fms/internal/features/banks/domain"
	"fms/internal/features/banks/queries/listbanks"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(repo domain.Repository) *Feature { return &Feature{repo} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/banks", "POST /api/banks", "PUT /api/banks/{id}", "DELETE /api/banks/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listbanks.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createbank.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updatebank.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deletebank.REST(f.repo))
}
