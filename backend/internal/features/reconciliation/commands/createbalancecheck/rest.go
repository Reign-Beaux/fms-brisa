package createbalancecheck

import (
	"encoding/json"
	"errors"
	"fms/internal/features/reconciliation/domain"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			AccountID string `json:"account_id"`
			Amount    string `json:"amount"`
		}
		d := json.NewDecoder(r.Body)
		err := d.Decode(&b)
		if err != nil {
			var e *json.UnmarshalTypeError
			if errors.As(err, &e) && e.Field != "" {
				rest.WriteError(w, kernel.Invalid("Cuerpo inválido", map[string]any{"field": e.Field}))
				return
			}
			rest.WriteError(w, kernel.Invalid("Cuerpo inválido", nil))
			return
		}
		var extra any
		if d.Decode(&extra) != io.EOF {
			rest.WriteError(w, kernel.Invalid("Cuerpo inválido", nil))
			return
		}
		result, err := Handle(r.Context(), repo, b.AccountID, b.Amount)
		if err != nil {
			rest.WriteError(w, err)
			return
		}
		rest.WriteJSON(w, http.StatusCreated, result)
	}
}
