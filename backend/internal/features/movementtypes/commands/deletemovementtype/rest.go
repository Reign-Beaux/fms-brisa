package deletemovementtype

import (
	"fms/internal/features/movementtypes/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := Handle(r.Context(), repo, r.PathValue("id")); err != nil {
			rest.WriteError(w, err)
			return
		}
		w.WriteHeader(204)
	}
}
