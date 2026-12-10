package listbanks

import (
	"fms/internal/features/banks/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := Handle(r.Context(), repo)
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		if items == nil {
			items = []domain.Bank{}
		}
		rest.WriteJSON(w, 200, map[string]any{"items": items})
	}
}
