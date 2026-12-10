package accountmovements

import (
	"fms/internal/features/accountmovements/commands/createmovement"
	"fms/internal/features/accountmovements/commands/deletemovement"
	"fms/internal/features/accountmovements/commands/updatemovement"
	"fms/internal/features/accountmovements/domain"
	"fms/internal/features/accountmovements/queries/listmovements"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(r domain.Repository) *Feature { return &Feature{r} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/accounts/{id}/movements", "POST /api/accounts/{id}/movements", "PUT /api/account-movements/{id}", "DELETE /api/account-movements/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listmovements.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createmovement.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updatemovement.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deletemovement.REST(f.repo))
}
