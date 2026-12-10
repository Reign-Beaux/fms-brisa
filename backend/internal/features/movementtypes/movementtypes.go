package movementtypes

import (
	"fms/internal/features/movementtypes/commands/createmovementtype"
	"fms/internal/features/movementtypes/commands/deletemovementtype"
	"fms/internal/features/movementtypes/commands/updatemovementtype"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/features/movementtypes/queries/listmovementtypes"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(repo domain.Repository) *Feature { return &Feature{repo} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/movement-types", "POST /api/movement-types", "PUT /api/movement-types/{id}", "DELETE /api/movement-types/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listmovementtypes.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createmovementtype.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updatemovementtype.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deletemovementtype.REST(f.repo))
}
