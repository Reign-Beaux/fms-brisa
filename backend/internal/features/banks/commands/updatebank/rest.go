package updatebank

import (
	"fms/internal/features/banks/commands/createbank"
	"fms/internal/features/banks/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name, err := createbank.Decode(r)
		if err == nil {
			var b domain.Bank
			b, err = Handle(r.Context(), repo, r.PathValue("id"), name)
			if err == nil {
				rest.WriteJSON(w, 200, b)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
