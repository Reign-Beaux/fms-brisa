package deletemovement

import (
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if e := Handle(r.Context(), repo, r.PathValue("id")); e != nil {
			rest.WriteError(w, e)
			return
		}
		w.WriteHeader(204)
	}
}
