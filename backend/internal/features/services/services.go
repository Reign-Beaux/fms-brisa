package services

import (
	"fms/internal/features/services/commands/createservice"
	"fms/internal/features/services/commands/deleteservice"
	"fms/internal/features/services/commands/updateservice"
	"fms/internal/features/services/domain"
	"fms/internal/features/services/queries/listservices"
	"net/http"
)

type Feature struct{ repo domain.Repository }

func New(repo domain.Repository) *Feature { return &Feature{repo} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/services", "POST /api/services", "PUT /api/services/{id}", "DELETE /api/services/{id}"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc(f.Routes()[0], listservices.REST(f.repo))
	m.HandleFunc(f.Routes()[1], createservice.REST(f.repo))
	m.HandleFunc(f.Routes()[2], updateservice.REST(f.repo))
	m.HandleFunc(f.Routes()[3], deleteservice.REST(f.repo))
}
