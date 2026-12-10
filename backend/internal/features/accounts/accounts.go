package accounts

import (
	"fms/internal/features/accounts/commands/createaccount"
	"fms/internal/features/accounts/commands/deleteaccount"
	"fms/internal/features/accounts/commands/updateaccount"
	"fms/internal/features/accounts/domain"
	"fms/internal/features/accounts/queries/listaccounts"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(r domain.Repository) *Feature { return &Feature{r} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/accounts", "POST /api/accounts", "PUT /api/accounts/{id}", "DELETE /api/accounts/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listaccounts.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createaccount.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updateaccount.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deleteaccount.REST(f.repo))
}
