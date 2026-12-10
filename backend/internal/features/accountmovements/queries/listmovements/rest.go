package listmovements

import (
	"fms/internal/features/accountmovements/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, b, e := Handle(r.Context(), repo, r.PathValue("id"), r.URL.Query().Get("month"))
		if e != nil {
			rest.WriteError(w, e)
			return
		}
		if items == nil {
			items = []domain.Movement{}
		}
		rest.WriteJSON(w, 200, map[string]any{"items": items, "balance": b})
	}
}
