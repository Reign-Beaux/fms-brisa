package getledger

import (
	"fms/internal/features/ledger/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := Handle(r.Context(), repo, r.URL.Query().Get("month"))
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		rest.WriteJSON(w, http.StatusOK, result)
	}
}
