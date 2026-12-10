package creditcards

import (
	"fms/internal/features/creditcards/commands/createcreditcard"
	"fms/internal/features/creditcards/commands/deletecreditcard"
	"fms/internal/features/creditcards/commands/updatecreditcard"
	"fms/internal/features/creditcards/domain"
	"fms/internal/features/creditcards/queries/listcreditcards"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(r domain.Repository) *Feature { return &Feature{r} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/credit-cards", "POST /api/credit-cards", "PUT /api/credit-cards/{id}", "DELETE /api/credit-cards/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listcreditcards.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createcreditcard.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updatecreditcard.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deletecreditcard.REST(f.repo))
}
