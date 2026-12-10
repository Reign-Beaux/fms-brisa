package getsession

import (
	"fms/internal/features/users/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		value := ""
		if c, err := r.Cookie(rest.UserCookie); err == nil {
			value = c.Value
		}
		u, err := Handle(r.Context(), repo, value)
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		rest.WriteJSON(w, 200, u)
	}
}
