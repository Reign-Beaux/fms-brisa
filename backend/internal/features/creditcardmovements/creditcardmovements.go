package creditcardmovements

import (
	"fms/internal/features/creditcardmovements/commands/createmovement"
	"fms/internal/features/creditcardmovements/commands/deletemovement"
	"fms/internal/features/creditcardmovements/commands/updatemovement"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/features/creditcardmovements/queries/listmovements"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(r domain.Repository) *Feature { return &Feature{r} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/credit-cards/{id}/movements", "POST /api/credit-cards/{id}/movements", "PUT /api/credit-card-movements/{id}", "DELETE /api/credit-card-movements/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listmovements.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createmovement.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updatemovement.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deletemovement.REST(f.repo))
}
