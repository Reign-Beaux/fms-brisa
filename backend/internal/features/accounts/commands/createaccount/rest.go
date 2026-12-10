package createaccount

import (
	"encoding/json"
	"errors"
	"fms/internal/features/accounts/domain"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func Decode(r *http.Request) (string, string, error) {
	var b struct {
		BankID string `json:"bank_id"`
		Value  string `json:"account_number"`
	}
	d := json.NewDecoder(r.Body)
	if err := d.Decode(&b); err != nil {
		var e *json.UnmarshalTypeError
		if errors.As(err, &e) && e.Field != "" {
			return "", "", kernel.Invalid("Cuerpo inválido", map[string]any{"field": e.Field})
		}
		return "", "", kernel.Invalid("Cuerpo inválido", nil)
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return "", "", kernel.Invalid("Cuerpo inválido", nil)
	}
	return b.BankID, b.Value, nil
}
func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, v, err := Decode(r)
		if err == nil {
			var item domain.Account
			item, err = Handle(r.Context(), repo, b, v)
			if err == nil {
				rest.WriteJSON(w, 201, item)
				return
			}
		}
		rest.WriteError(w, err)
	}
}
