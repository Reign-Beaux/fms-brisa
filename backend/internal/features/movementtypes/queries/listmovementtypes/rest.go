package listmovementtypes

import (
	"fms/internal/features/movementtypes/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := Handle(r.Context(), repo, r.URL.Query().Get("applies_to"))
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		if items == nil {
			items = []domain.MovementType{}
		}
		rest.WriteJSON(w, 200, map[string]any{"items": items})
	}
}
