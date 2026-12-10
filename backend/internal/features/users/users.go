package users

import (
	"fms/internal/features/users/commands/createsession"
	"fms/internal/features/users/commands/deletesession"
	"fms/internal/features/users/domain"
	"fms/internal/features/users/queries/getsession"
	"fms/internal/features/users/queries/listusers"
	"net/http"
)

type Feature struct {
	repo   domain.Repository
	secure bool
}

func New(repo domain.Repository, secure bool) *Feature { return &Feature{repo, secure} }
func (f *Feature) Routes() []string {
	return []string{"GET /api/users", "POST /api/session", "GET /api/session", "DELETE /api/session"}
}
func (f *Feature) Register(m *http.ServeMux) {
	m.HandleFunc("GET /api/users", listusers.REST(f.repo))
	m.HandleFunc("GET /api/session", getsession.REST(f.repo))
	m.HandleFunc("POST /api/session", createsession.REST(f.repo, func(v string) *http.Cookie { return cookie(v, f.secure) }))
	m.HandleFunc("DELETE /api/session", deletesession.REST(func() *http.Cookie { return deleteCookie(f.secure) }))
}
