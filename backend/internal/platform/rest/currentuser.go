package rest

import (
	"context"
	"fms/internal/kernel"
	"github.com/google/uuid"
	"net/http"
	"strings"
)

const UserCookie = "fms_user"

type UserResolver interface {
	UserExists(context.Context, uuid.UUID) (bool, error)
}

func CurrentUser(resolver UserResolver, public map[string]bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/api/") || public[r.Method+" "+r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}
			unauthorized := func() { WriteError(w, kernel.Unauthorized("Selecciona un usuario")) }
			cookie, err := r.Cookie(UserCookie)
			if err != nil {
				unauthorized()
				return
			}
			id, err := uuid.Parse(cookie.Value)
			if err != nil {
				unauthorized()
				return
			}
			exists, err := resolver.UserExists(r.Context(), id)
			if err != nil {
				WriteError(w, err)
				return
			}
			if !exists {
				unauthorized()
				return
			}
			next.ServeHTTP(w, r.WithContext(kernel.WithActor(r.Context(), kernel.Actor{UserID: id})))
		})
	}
}
