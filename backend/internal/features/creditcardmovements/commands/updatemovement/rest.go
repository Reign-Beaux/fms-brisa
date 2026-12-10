package updatemovement

import (
	"fms/internal/features/creditcardmovements/commands/createmovement"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, e := createmovement.Decode(r)
		if e == nil {
			var m domain.Movement
			m, e = Handle(r.Context(), repo, r.PathValue("id"), b)
			if e == nil {
				rest.WriteJSON(w, 200, m)
				return
			}
		}
		rest.WriteError(w, e)
	}
}
