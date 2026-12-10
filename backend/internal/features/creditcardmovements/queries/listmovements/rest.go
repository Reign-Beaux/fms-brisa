package listmovements

import (
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, charges, payments, e := Handle(r.Context(), repo, r.PathValue("id"), r.URL.Query().Get("month"))
		if e != nil {
			rest.WriteError(w, e)
			return
		}
		if items == nil {
			items = []domain.Movement{}
		}
		rest.WriteJSON(w, 200, map[string]any{"items": items, "charges_total": charges, "payments_total": payments})
	}
}
