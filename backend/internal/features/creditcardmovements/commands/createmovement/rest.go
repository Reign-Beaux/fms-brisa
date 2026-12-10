package createmovement

import (
	"encoding/json"
	"errors"
	"fms/internal/features/creditcardmovements/domain"
	"fms/internal/kernel"
	"fms/internal/platform/rest"
	"io"
	"net/http"
)

func Decode(r *http.Request) (Body, error) {
	var b Body
	d := json.NewDecoder(r.Body)
	if err := d.Decode(&b); err != nil {
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) && te.Field != "" {
			return b, kernel.Invalid("Cuerpo inválido", map[string]any{"field": te.Field})
		}
		return b, kernel.Invalid("Cuerpo inválido", nil)
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return b, kernel.Invalid("Cuerpo inválido", nil)
	}
	return b, nil
}
func REST(repo domain.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, e := Decode(r)
		if e == nil {
			var m domain.Movement
			m, e = Handle(r.Context(), repo, r.PathValue("id"), b)
			if e == nil {
				rest.WriteJSON(w, 201, m)
				return
			}
		}
		rest.WriteError(w, e)
	}
}
