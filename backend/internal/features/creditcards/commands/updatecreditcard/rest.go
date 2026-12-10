package updatecreditcard

import (
	"fms/internal/features/creditcards/commands/createcreditcard"
	"fms/internal/features/creditcards/domain"
	"fms/internal/platform/rest"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, v, err := createcreditcard.Decode(r)
		if err == nil {
			var item domain.CreditCard
			item, err = Handle(r.Context(), repo, r.PathValue("id"), b, v)
			if err == nil {
				rest.WriteJSON(w, 200, item)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
