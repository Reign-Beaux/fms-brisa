package updateservice

import (
	"fms/internal/features/services/commands/createservice"
	"fms/internal/features/services/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := createservice.Decode(r)
		if err == nil {
			var b domain.Service
			b, err = Handle(r.Context(), repo, r.PathValue("id"), name)
			if err == nil {
				rest.WriteJSON(w, 200, b)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
