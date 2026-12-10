package listservices

import (
	"fms/internal/features/services/domain"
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
			items = []domain.Service{}
		}
		rest.WriteJSON(w, 200, map[string]any{"items": items})
	}
}
