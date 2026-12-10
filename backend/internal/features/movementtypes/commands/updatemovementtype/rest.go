package updatemovementtype

import (
	"fms/internal/features/movementtypes/commands/createmovementtype"
	"fms/internal/features/movementtypes/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m, err := createmovementtype.Decode(r)
		if err == nil {
			m, err = Handle(r.Context(), repo, r.PathValue("id"), m)
			if err == nil {
				rest.WriteJSON(w, 200, m)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
